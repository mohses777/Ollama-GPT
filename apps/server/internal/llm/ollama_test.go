package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeOllama(t *testing.T, tags, chat string) *Ollama {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(tags)) })
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(chat)) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return NewOllama(srv.URL)
}

const tags = `{"models":[{"name":"qwen3:4b"},{"name":"big:latest","remote_host":"https://ollama.com"}]}`

func TestCheck(t *testing.T) {
	o := fakeOllama(t, tags, "")
	ctx := context.Background()
	if err := o.Check(ctx, "qwen3:4b"); err != nil {
		t.Fatal(err)
	}
	if err := o.Check(ctx, "qwen3:1.7b"); !errors.Is(err, ErrModelMissing) || !strings.Contains(err.Error(), "ollama pull qwen3:1.7b") {
		t.Fatalf("missing model: %v", err)
	}
	if err := o.Check(ctx, "big"); !errors.Is(err, ErrNotLocal) {
		t.Fatalf("remote model: %v", err)
	}
	if err := o.Check(ctx, "x:cloud"); !errors.Is(err, ErrNotLocal) {
		t.Fatalf("cloud model: %v", err)
	}
	if err := NewOllama("http://127.0.0.1:1").Check(ctx, "qwen3:4b"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unreachable: %v", err)
	}
}

func TestChatStreams(t *testing.T) {
	stream := `{"message":{"thinking":"hm"}}
{"message":{"content":"Hel"}}
{"message":{"content":"lo"}}
{"done":true}
`
	o := fakeOllama(t, tags, stream)
	var text string
	var thought bool
	err := o.Chat(context.Background(), Request{Model: "qwen3:4b"}, func(c Chunk) {
		text += c.Text
		thought = thought || c.Thinking
	})
	if err != nil || text != "Hello" || !thought {
		t.Fatalf("text=%q thought=%v err=%v", text, thought, err)
	}
}

func TestChatReportsProblems(t *testing.T) {
	ctx := context.Background()
	o := fakeOllama(t, tags, `{"message":{"content":"a"}}`+"\n")
	if err := o.Chat(ctx, Request{Model: "qwen3:4b"}, func(Chunk) {}); err == nil {
		t.Fatal("truncated stream was treated as success")
	}
	o = fakeOllama(t, tags, `{"error":"model requires more system memory"}`+"\n")
	err := o.Chat(ctx, Request{Model: "qwen3:4b"}, func(Chunk) {})
	if err == nil || !strings.Contains(err.Error(), "more system memory") {
		t.Fatalf("err = %v", err)
	}
}
