package chat

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

const (
	DefaultTitle = "New chat"

	contextTokens = 8192
	answerTokens  = 2048

	promptBytes = (contextTokens - answerTokens) * 3
	titleRunes  = 60

	systemPrompt = "You are a helpful assistant running privately on the user's computer. " +
		"Be accurate and concise. If you do not know something, say so."
)

var (
	ErrEmpty   = errors.New("The message is empty.")
	ErrTooLong = errors.New("The message is too long for the model to read at once.")
	ErrBusy    = errors.New("This conversation is already waiting for an answer.")
)

type Event struct {
	Type string
	Data any
}

type (
	StatusData struct {
		Stage string `json:"stage"`

		UserMessage *storage.Message `json:"user_message,omitempty"`
		Answer      *storage.Message `json:"answer,omitempty"`
	}
	TokenData struct {
		Text string `json:"text"`
	}
	ThinkingData struct {
		Text string `json:"text"`
	}
	DoneData struct {
		MessageID int64  `json:"message_id"`
		Status    string `json:"status"`
	}
	ErrorData struct {
		MessageID int64  `json:"message_id"`
		Message   string `json:"message"`
	}
)

type Service struct {
	store *storage.Store
	llm   llm.Provider
	model string
	slot  chan struct{}

	mu     sync.Mutex
	active map[int64]*Turn
}

const ModelSetting = "model"

func (s *Service) ActiveModel(ctx context.Context) string {
	if saved, err := s.store.Setting(ctx, ModelSetting); err == nil && saved != "" {
		return saved
	}
	return s.model
}

func (s *Service) StopAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.active {
		t.cancel()
	}
}

func NewService(store *storage.Store, provider llm.Provider, model string) *Service {
	return &Service{store: store, llm: provider, model: model,
		slot: make(chan struct{}, 1), active: map[int64]*Turn{}}
}

type Turn struct {
	svc          *Service
	conversation int64
	user, answer storage.Message
	model        string
	prompt       []llm.Message
	ctx          context.Context
	cancel       context.CancelFunc
}

func (s *Service) Start(ctx context.Context, conversationID int64, content string) (*Turn, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrEmpty
	}
	if len(content) > promptBytes {
		return nil, ErrTooLong
	}

	t := &Turn{svc: s, conversation: conversationID, model: s.ActiveModel(ctx)}
	t.ctx, t.cancel = context.WithCancel(ctx)
	s.mu.Lock()
	if s.active[conversationID] != nil {
		s.mu.Unlock()
		t.cancel()
		return nil, ErrBusy
	}
	s.active[conversationID] = t
	s.mu.Unlock()

	if err := t.save(content); err != nil {
		t.release()
		return nil, err
	}
	return t, nil
}

func (t *Turn) save(content string) error {
	s := t.svc
	conversation, err := s.store.Conversation(t.ctx, t.conversation)
	if err != nil {
		return err
	}
	history, err := s.store.Messages(t.ctx, t.conversation)
	if err != nil {
		return err
	}
	title := ""
	if len(history) == 0 && conversation.Title == DefaultTitle {
		title = makeTitle(content)
	}
	user, answer, err := s.store.AddTurn(t.ctx, t.conversation, content, t.model, title)
	if err != nil {
		return err
	}
	t.prompt = buildPrompt(append(history, user))
	s.mu.Lock()
	t.user, t.answer = user, answer
	s.mu.Unlock()
	return nil
}

func (t *Turn) release() {
	t.cancel()
	t.svc.mu.Lock()
	delete(t.svc.active, t.conversation)
	t.svc.mu.Unlock()
}

func (t *Turn) Run(emit func(Event)) {
	defer t.release()
	s := t.svc

	var text, thinking strings.Builder
	var thinkingMs int64
	err := t.generate(&text, &thinking, &thinkingMs, emit)

	status := storage.StatusComplete
	switch {
	case err == nil:
	case t.ctx.Err() != nil:
		status = storage.StatusStopped
	default:
		status = storage.StatusError
	}

	saveErr := s.store.FinishMessage(context.WithoutCancel(t.ctx), t.answer.ID, text.String(), thinking.String(), thinkingMs, status)
	if status != storage.StatusError && saveErr != nil && !errors.Is(saveErr, storage.ErrNotFound) {
		err, status = errors.New("The answer could not be saved."), storage.StatusError
	}
	if status == storage.StatusError {
		emit(Event{"error", ErrorData{t.answer.ID, err.Error()}})
		return
	}
	emit(Event{"done", DoneData{t.answer.ID, status}})
}

func (t *Turn) generate(text, thinking *strings.Builder, thinkingMs *int64, emit func(Event)) error {
	s := t.svc
	first := StatusData{Stage: "reading", UserMessage: &t.user, Answer: &t.answer}
	select {
	case s.slot <- struct{}{}:
		emit(Event{"status", first})
	default:
		first.Stage = "queued"
		emit(Event{"status", first})
		select {
		case s.slot <- struct{}{}:
			emit(Event{"status", StatusData{Stage: "reading"}})
		case <-t.ctx.Done():
			return t.ctx.Err()
		}
	}
	defer func() { <-s.slot }()

	stage := "reading"
	var started time.Time
	setStage := func(next string) {
		if stage != next {
			stage = next
			emit(Event{"status", StatusData{Stage: next}})
		}
	}
	return s.llm.Chat(t.ctx, llm.Request{
		Model:         t.model,
		Messages:      t.prompt,
		ContextTokens: contextTokens,
		MaxTokens:     answerTokens,
	}, func(c llm.Chunk) {
		if c.Thinking != "" {
			if started.IsZero() {
				started = time.Now()
			}
			*thinkingMs = time.Since(started).Milliseconds()
			setStage("thinking")
			thinking.WriteString(c.Thinking)
			emit(Event{"thinking", ThinkingData{c.Thinking}})
			return
		}
		if !started.IsZero() && stage == "thinking" {
			*thinkingMs = time.Since(started).Milliseconds()
		}
		setStage("writing")
		text.WriteString(c.Text)
		emit(Event{"token", TokenData{c.Text}})
	})
}

func (s *Service) Stop(messageID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.active {
		if t.answer.ID == messageID {
			t.cancel()
			return true
		}
	}
	return false
}

func (s *Service) StopConversation(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.active[id]; t != nil {
		t.cancel()
	}
}

func buildPrompt(history []storage.Message) []llm.Message {
	start, used := len(history), 0
	for i := len(history) - 1; i >= 0; i-- {
		used += len(history[i].Content)
		if used > promptBytes && i < len(history)-1 {
			break
		}
		start = i
	}

	for start < len(history)-1 && history[start].Role != "user" {
		start++
	}
	prompt := []llm.Message{{Role: "system", Content: systemPrompt}}
	for _, m := range history[start:] {
		if m.Content != "" {
			prompt = append(prompt, llm.Message{Role: m.Role, Content: m.Content})
		}
	}
	return prompt
}

func makeTitle(content string) string {
	r := []rune(strings.Join(strings.Fields(content), " "))
	if len(r) > titleRunes {
		return strings.TrimSpace(string(r[:titleRunes])) + "…"
	}
	return string(r)
}
