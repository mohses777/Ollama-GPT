package docs

import (
	"context"
	"io"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

const (
	embedBatch    = 16
	embedTimeout  = 15 * time.Minute
	queryPrefix   = "search_query: "
	documentStart = "search_document: "
)

type Progress struct {
	Done, Total int
	Note        string
}

type Service struct {
	store *storage.Store
	llm   llm.Provider

	mu       sync.Mutex
	progress map[int64]Progress
}

const (
	tableEmbedLimit = 300
	textEmbedLimit  = 4000
)

func embedLimit(name string) int {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".csv", ".tsv", ".json", ".jsonl":
		return tableEmbedLimit
	}
	return textEmbedLimit
}

func (s *Service) setProgress(id int64, p Progress) {
	s.mu.Lock()
	s.progress[id] = p
	s.mu.Unlock()
}

func (s *Service) Describe(a storage.Attachment) storage.Attachment {
	s.mu.Lock()
	p := s.progress[a.ID]
	s.mu.Unlock()
	a.Done, a.Total, a.Note = p.Done, p.Total, p.Note
	if a.Status == storage.AttachReady {
		a.Done = 0
	}
	return a
}

func NewService(store *storage.Store, provider llm.Provider) *Service {
	return &Service{store: store, llm: provider, progress: map[int64]Progress{}}
}

func (s *Service) Upload(ctx context.Context, name string, data []byte) (storage.Attachment, error) {
	kind, pages, err := Extract(name, data)
	if err != nil {
		return storage.Attachment{}, err
	}
	a, err := s.store.CreateAttachment(ctx, name, kind, int64(len(data)))
	if err != nil {
		return a, err
	}
	pageCount := 0
	if kind == "pdf" {
		pageCount = len(pages)
	}
	pieces := Chunk(pages)
	limit := embedLimit(name)
	if len(pieces) > limit {
		if summary := Profile(name, data); summary != "" {
			pieces = append([]Piece{{Page: 0, Text: summary}}, pieces...)
		}
	}
	go s.ingest(a.ID, pageCount, pieces, limit)
	return a, nil
}

func (s *Service) UploadSeismic(ctx context.Context, name string, r io.ReaderAt, size int64) (storage.Attachment, error) {
	if size > MaxSeismicBytes {
		return storage.Attachment{}, ErrTooBigSeismic
	}
	summary, err := SegySummary(name, r, size)
	if err != nil {
		return storage.Attachment{}, err
	}
	a, err := s.store.CreateAttachment(ctx, name, "segy", size)
	if err != nil {
		return a, err
	}
	go s.ingest(a.ID, 0, []Piece{{Text: summary}}, textEmbedLimit)
	return a, nil
}

func (s *Service) ingest(id int64, pages int, pieces []Piece, limit int) {
	ctx, cancel := context.WithTimeout(context.Background(), embedTimeout)
	defer cancel()
	chunks := make([]storage.Chunk, len(pieces))
	for i, p := range pieces {
		chunks[i] = storage.Chunk{Page: p.Page, Text: p.Text}
	}
	if len(chunks) > limit {
		s.setProgress(id, Progress{Note: "keyword search"})
	} else {
		s.embedAll(ctx, id, chunks)
	}
	if err := s.store.FinishAttachment(ctx, id, pages, chunks); err != nil {
		s.store.FailAttachment(context.WithoutCancel(ctx), id, "The file could not be saved.")
	}
}

func (s *Service) embedAll(ctx context.Context, id int64, chunks []storage.Chunk) {
	for start := 0; start < len(chunks); start += embedBatch {
		end := min(start+embedBatch, len(chunks))
		s.setProgress(id, Progress{Done: start, Total: len(chunks)})
		inputs := make([]string, 0, end-start)
		for _, c := range chunks[start:end] {
			inputs = append(inputs, documentStart+c.Text)
		}
		vectors, err := s.llm.Embed(ctx, inputs)
		if err != nil {
			for i := range chunks {
				chunks[i].Embedding = nil
			}
			return
		}
		for i, v := range vectors {
			chunks[start+i].Embedding = v
		}
	}
}

func cosine(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func keywordScore(query, text string) float64 {
	text = strings.ToLower(text)
	var score float64
	for _, w := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127)
	}) {
		if len([]rune(w)) < 4 {
			continue
		}
		score += float64(strings.Count(text, w))
	}
	return score
}

const relevanceCutoff = 0.55

var fileWords = []string{
	"file", "document", "doc ", "docs", "pdf", "attach", "upload", "spreadsheet", "csv", "excerpt",
	"the text", "this text", "the report", "the data", "this data", "the table", "the page", "the paper",
	"summarize", "summarise", "summary of", "seismic", "trace", "segy", "sgy",
}

func mentionsFiles(query string, chunks []storage.Chunk) bool {
	q := strings.ToLower(query) + " "
	for _, w := range fileWords {
		if strings.Contains(q, w) {
			return true
		}
	}
	seen := map[string]bool{}
	for _, c := range chunks {
		if seen[c.Name] {
			continue
		}
		seen[c.Name] = true
		stem := strings.ToLower(strings.TrimSuffix(c.Name, filepath.Ext(c.Name)))
		if len(stem) >= 4 && strings.Contains(q, stem) {
			return true
		}
	}
	return false
}

func (s *Service) Retrieve(ctx context.Context, conversationID int64, query string, budget int, forced bool) ([]storage.Source, error) {
	chunks, err := s.store.ConversationChunks(ctx, conversationID)
	if err != nil || len(chunks) == 0 {
		return nil, err
	}
	scores, semantic := s.score(ctx, chunks, query)
	if !forced && !mentionsFiles(query, chunks) {
		best := 0.0
		for _, v := range scores {
			best = max(best, v)
		}
		if semantic && best < relevanceCutoff || !semantic && best < 2 {
			return nil, nil
		}
	}
	total := 0
	for i, c := range chunks {
		total += len(c.Text)
		if strings.HasPrefix(c.Text, ProfilePrefix) {
			scores[i] = 1e9
		}
	}
	picked := chunks
	if total > budget {
		order := make([]int, len(chunks))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool { return scores[order[a]] > scores[order[b]] })
		used := 0
		keep := map[int]bool{}
		for _, i := range order {
			if used+len(chunks[i].Text) > budget || !semantic && scores[i] <= 0 {
				continue
			}
			keep[i] = true
			used += len(chunks[i].Text)
		}
		picked = nil
		for i, c := range chunks {
			if keep[i] {
				picked = append(picked, c)
			}
		}
	}
	sources := make([]storage.Source, len(picked))
	for i, c := range picked {
		sources[i] = storage.Source{N: i + 1, Name: c.Name, Page: c.Page, Text: c.Text}
	}
	return sources, nil
}

func (s *Service) score(ctx context.Context, chunks []storage.Chunk, query string) ([]float64, bool) {
	scores := make([]float64, len(chunks))
	embedded := true
	for _, c := range chunks {
		if len(c.Embedding) == 0 {
			embedded = false
			break
		}
	}
	if embedded {
		timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if vectors, err := s.llm.Embed(timeout, []string{queryPrefix + query}); err == nil && len(vectors) == 1 {
			for i, c := range chunks {
				scores[i] = cosine(vectors[0], c.Embedding)
			}
			return scores, true
		}
	}
	for i, c := range chunks {
		scores[i] = keywordScore(query, c.Text)
	}
	return scores, false
}
