package chat

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ollama-gpt/internal/storage"
)

func upload(t *testing.T, s *Service, name, text string) storage.Attachment {
	t.Helper()
	a, err := s.Docs().Upload(context.Background(), name, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		got, err := s.store.Attachment(context.Background(), a.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == storage.AttachReady {
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("attachment never became ready")
	return a
}

func TestAttachedFileIsCitedAndSaved(t *testing.T) {
	f := &fake{tokens: []string{"ok"}}
	s, store, id := newService(t, f)
	a := upload(t, s, "policy.txt", "Refunds are accepted within 30 days of purchase.")

	turn, err := s.Start(context.Background(), id, "What is the refund window?", []int64{a.ID})
	if err != nil {
		t.Fatal(err)
	}
	var events []Event
	turn.Run(func(e Event) { events = append(events, e) })

	var sources []storage.Source
	for _, e := range events {
		if e.Type == "sources" {
			sources = e.Data.(SourcesData).Sources
		}
	}
	if len(sources) != 1 || sources[0].N != 1 || sources[0].Name != "policy.txt" {
		t.Fatalf("sources = %+v", sources)
	}

	sent := f.seen[len(f.seen)-1]
	last := sent[len(sent)-1].Content
	if !strings.Contains(last, "[1] policy.txt") || !strings.Contains(last, "30 days") || !strings.HasSuffix(last, "What is the refund window?") {
		t.Fatalf("model prompt = %q", last)
	}

	msgs, _ := store.Messages(context.Background(), id)
	if msgs[0].Content != "What is the refund window?" {
		t.Fatalf("the saved question must stay as typed: %q", msgs[0].Content)
	}
	if len(msgs[0].Attachments) != 1 || msgs[0].Attachments[0].Name != "policy.txt" {
		t.Fatalf("attachments = %+v", msgs[0].Attachments)
	}
	if len(msgs[1].Sources) != 1 {
		t.Fatalf("answer sources = %+v", msgs[1].Sources)
	}
}

func TestLongFilesOnlySendTheRelevantParts(t *testing.T) {
	f := &fake{tokens: []string{"ok"}}
	s, _, id := newService(t, f)
	filler := strings.Repeat("The weather report mentions clouds and mild wind. ", 160)
	text := filler + "\n\nThe warranty period for the espresso machine is 24 months.\n\n" + filler
	a := upload(t, s, "manual.txt", text)

	turn, err := s.Start(context.Background(), id, "How long is the espresso machine warranty?", []int64{a.ID})
	if err != nil {
		t.Fatal(err)
	}
	var sources []storage.Source
	turn.Run(func(e Event) {
		if e.Type == "sources" {
			sources = e.Data.(SourcesData).Sources
		}
	})
	if len(sources) == 0 {
		t.Fatal("no sources")
	}
	total, found := 0, false
	for _, src := range sources {
		total += len(src.Text)
		found = found || strings.Contains(src.Text, "24 months")
	}
	if !found || total > contextBytes {
		t.Fatalf("found=%v total=%d (limit %d)", found, total, contextBytes)
	}
}

func TestAttachmentsAreCheckedBeforeSending(t *testing.T) {
	s, store, id := newService(t, &fake{tokens: []string{"ok"}})
	if _, err := s.Start(context.Background(), id, "hi", []int64{999}); !errors.Is(err, ErrAttach) {
		t.Fatalf("unknown attachment: %v", err)
	}
	a := upload(t, s, "once.txt", "only once")
	turn, err := s.Start(context.Background(), id, "first", []int64{a.ID})
	if err != nil {
		t.Fatal(err)
	}
	turn.Run(func(Event) {})
	if _, err := s.Start(context.Background(), id, "again", []int64{a.ID}); !errors.Is(err, ErrAttach) {
		t.Fatalf("reused attachment: %v", err)
	}
	msgs, _ := store.Messages(context.Background(), id)
	if len(msgs) != 2 {
		t.Fatalf("a refused message must not be saved: %d messages", len(msgs))
	}
}

func TestAttachmentOnlyMessageGetsAPrompt(t *testing.T) {
	s, store, id := newService(t, &fake{tokens: []string{"ok"}})
	a := upload(t, s, "notes.txt", "meeting notes")
	turn, err := s.Start(context.Background(), id, "  ", []int64{a.ID})
	if err != nil {
		t.Fatal(err)
	}
	turn.Run(func(Event) {})
	msgs, _ := store.Messages(context.Background(), id)
	if msgs[0].Content != "Please read the attached files." {
		t.Fatalf("content = %q", msgs[0].Content)
	}
}

func TestDeletingAConversationDeletesItsFiles(t *testing.T) {
	s, store, id := newService(t, &fake{tokens: []string{"ok"}})
	a := upload(t, s, "private.txt", "secret")
	turn, _ := s.Start(context.Background(), id, "read it", []int64{a.ID})
	turn.Run(func(Event) {})
	if err := store.DeleteConversation(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Attachment(context.Background(), a.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("attachment survived: %v", err)
	}
	chunks, _ := store.ConversationChunks(context.Background(), id)
	if len(chunks) != 0 {
		t.Fatalf("%d chunks survived", len(chunks))
	}
}
