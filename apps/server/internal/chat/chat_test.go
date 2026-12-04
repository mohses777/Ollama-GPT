package chat

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

type fake struct {
	tokens  []string
	thinks  bool
	err     error
	block   chan struct{}
	started chan struct{}
	mu      sync.Mutex
	seen    [][]llm.Message
}

func (f *fake) Check(context.Context, string) error { return nil }

func (f *fake) Models(context.Context) ([]llm.ModelInfo, error) { return nil, nil }

func (f *fake) Embed(context.Context, []string) ([][]float32, error) { return nil, llm.ErrEmbedMissing }

func (f *fake) Chat(ctx context.Context, req llm.Request, on func(llm.Chunk)) error {
	f.mu.Lock()
	f.seen = append(f.seen, req.Messages)
	f.mu.Unlock()
	if f.started != nil {
		f.started <- struct{}{}
	}
	if f.thinks {
		on(llm.Chunk{Thinking: "hm"})
	}
	for _, tok := range f.tokens {
		on(llm.Chunk{Text: tok})
	}
	if f.block != nil {
		select {
		case <-f.block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return f.err
}

func newService(t *testing.T, f *fake) (*Service, *storage.Store, int64) {
	t.Helper()
	store, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	c, err := store.CreateConversation(context.Background(), DefaultTitle)
	if err != nil {
		t.Fatal(err)
	}
	return NewService(store, f, "test-model"), store, c.ID
}

func run(t *testing.T, s *Service, id int64, text string) (events []Event, err error) {
	t.Helper()
	turn, err := s.Start(context.Background(), id, text, nil)
	if err != nil {
		return nil, err
	}
	turn.Run(func(e Event) { events = append(events, e) })
	return events, nil
}

func TestAnswerIsStreamedAndSaved(t *testing.T) {
	s, store, id := newService(t, &fake{tokens: []string{"Hel", "lo"}, thinks: true})
	events, err := run(t, s, id, "  Say hello  ")
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, e := range events {
		types = append(types, e.Type)
	}
	if got := strings.Join(types, ","); got != "status,status,thinking,status,token,token,done" {
		t.Fatalf("events = %s", got)
	}
	msgs, _ := store.Messages(context.Background(), id)
	if len(msgs) != 2 || msgs[0].Content != "Say hello" || msgs[1].Content != "Hello" || msgs[1].Status != storage.StatusComplete || msgs[1].Thinking != "hm" {
		t.Fatalf("saved: %+v", msgs)
	}
	conv, _ := store.Conversation(context.Background(), id)
	if conv.Title != "Say hello" {
		t.Fatalf("title = %q", conv.Title)
	}
}

func TestModelFailureIsSavedAsError(t *testing.T) {
	s, store, id := newService(t, &fake{tokens: []string{"partial"}, err: llm.ErrUnavailable})
	events, _ := run(t, s, id, "hi")
	last := events[len(events)-1]
	if last.Type != "error" || !strings.Contains(last.Data.(ErrorData).Message, "Ollama is not running") {
		t.Fatalf("last event = %+v", last)
	}
	msgs, _ := store.Messages(context.Background(), id)
	if msgs[1].Status != storage.StatusError || msgs[1].Content != "partial" {
		t.Fatalf("saved: %+v", msgs[1])
	}
}

func TestStopKeepsPartialAnswer(t *testing.T) {
	f := &fake{tokens: []string{"part"}, block: make(chan struct{}), started: make(chan struct{}, 1)}
	s, store, id := newService(t, f)
	turn, err := s.Start(context.Background(), id, "go", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan []Event)
	go func() {
		var ev []Event
		turn.Run(func(e Event) { ev = append(ev, e) })
		done <- ev
	}()
	<-f.started
	msgs, _ := store.Messages(context.Background(), id)
	if !s.Stop(msgs[1].ID) {
		t.Fatal("Stop did not find the running answer")
	}
	ev := <-done
	if d := ev[len(ev)-1]; d.Type != "done" || d.Data.(DoneData).Status != storage.StatusStopped {
		t.Fatalf("last event = %+v", d)
	}
	msgs, _ = store.Messages(context.Background(), id)
	if msgs[1].Status != storage.StatusStopped || msgs[1].Content != "part" {
		t.Fatalf("saved: %+v", msgs[1])
	}
	if s.Stop(msgs[1].ID) {
		t.Fatal("Stop succeeded for a finished answer")
	}
}

func TestOneAnswerAtATime(t *testing.T) {
	f := &fake{block: make(chan struct{}), started: make(chan struct{}, 2)}
	s, store, first := newService(t, f)
	second, _ := store.CreateConversation(context.Background(), DefaultTitle)

	t1, _ := s.Start(context.Background(), first, "one", nil)
	if _, err := s.Start(context.Background(), first, "again", nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("same conversation twice: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); t1.Run(func(Event) {}) }()
	<-f.started

	t2, _ := s.Start(context.Background(), second.ID, "two", nil)
	var stages []string
	go func() {
		defer wg.Done()
		t2.Run(func(e Event) {
			if sd, ok := e.Data.(StatusData); ok {
				stages = append(stages, sd.Stage)
			}
		})
	}()
	time.Sleep(50 * time.Millisecond)
	select {
	case <-f.started:
		t.Fatal("second answer started while the first was running")
	default:
	}
	f.block <- struct{}{}
	<-f.started
	f.block <- struct{}{}
	wg.Wait()
	if len(stages) < 2 || stages[0] != "queued" || stages[1] != "reading" {
		t.Fatalf("stages = %v", stages)
	}
}

func TestValidation(t *testing.T) {
	s, _, id := newService(t, &fake{})
	if _, err := s.Start(context.Background(), id, " \n ", nil); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := s.Start(context.Background(), id, strings.Repeat("x", promptBytes+1), nil); !errors.Is(err, ErrTooLong) {
		t.Fatalf("long: %v", err)
	}
	if _, err := s.Start(context.Background(), 999, "hi", nil); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("missing conversation: %v", err)
	}

	if _, err := run(t, s, id, "hi"); err != nil {
		t.Fatal(err)
	}
}

func TestPromptDropsOldestMessages(t *testing.T) {
	big := strings.Repeat("x", promptBytes/2)
	history := []storage.Message{
		{Role: "user", Content: "oldest"}, {Role: "assistant", Content: big},
		{Role: "user", Content: big}, {Role: "assistant", Content: "reply"},
		{Role: "user", Content: "latest"},
	}
	p := buildPrompt(history)
	if p[0].Role != "system" || p[len(p)-1].Content != "latest" {
		t.Fatalf("bad prompt shape: %+v", p)
	}
	if p[1].Role != "user" {
		t.Fatalf("prompt opens with %q after the system message", p[1].Role)
	}
	for _, m := range p {
		if m.Content == "oldest" {
			t.Fatal("oldest message was kept")
		}
	}
	if len(buildPrompt(history[4:])) != 2 {
		t.Fatal("single message prompt wrong")
	}
}

func TestTitle(t *testing.T) {
	if got := makeTitle("a\n  b\tc"); got != "a b c" {
		t.Fatal(got)
	}
	if got := makeTitle(strings.Repeat("é", 100)); len([]rune(got)) != titleRunes+1 {
		t.Fatalf("len = %d", len([]rune(got)))
	}
}
