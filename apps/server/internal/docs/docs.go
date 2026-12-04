package docs

import (
	"context"
	"math"
	"sort"
	"strings"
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

type Service struct {
	store *storage.Store
	llm   llm.Provider
}

func NewService(store *storage.Store, provider llm.Provider) *Service {
	return &Service{store: store, llm: provider}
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
	go s.ingest(a.ID, pageCount, Chunk(pages))
	return a, nil
}

func (s *Service) ingest(id int64, pages int, pieces []Piece) {
	ctx, cancel := context.WithTimeout(context.Background(), embedTimeout)
	defer cancel()
	chunks := make([]storage.Chunk, len(pieces))
	for i, p := range pieces {
		chunks[i] = storage.Chunk{Page: p.Page, Text: p.Text}
	}
	s.embedAll(ctx, chunks)
	if err := s.store.FinishAttachment(ctx, id, pages, chunks); err != nil {
		s.store.FailAttachment(context.WithoutCancel(ctx), id, "The file could not be saved.")
	}
}

func (s *Service) embedAll(ctx context.Context, chunks []storage.Chunk) {
	for start := 0; start < len(chunks); start += embedBatch {
		end := min(start+embedBatch, len(chunks))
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
		if len([]rune(w)) < 3 {
			continue
		}
		score += float64(strings.Count(text, w))
	}
	return score
}

func (s *Service) Retrieve(ctx context.Context, conversationID int64, query string, budget int) ([]storage.Source, error) {
	chunks, err := s.store.ConversationChunks(ctx, conversationID)
	if err != nil || len(chunks) == 0 {
		return nil, err
	}
	total := 0
	for _, c := range chunks {
		total += len(c.Text)
	}
	picked := chunks
	if total > budget {
		scores := s.score(ctx, chunks, query)
		order := make([]int, len(chunks))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool { return scores[order[a]] > scores[order[b]] })
		used := 0
		keep := map[int]bool{}
		for _, i := range order {
			if used+len(chunks[i].Text) > budget {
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

func (s *Service) score(ctx context.Context, chunks []storage.Chunk, query string) []float64 {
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
			return scores
		}
	}
	for i, c := range chunks {
		scores[i] = keywordScore(query, c.Text)
	}
	return scores
}
