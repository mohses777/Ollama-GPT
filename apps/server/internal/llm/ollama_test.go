package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var lastThink bool

func fakeOllama(t *testing.T, tags, chat string) *Ollama {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(tags)) })
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Think bool `json:"think"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		lastThink = in.Think
		w.Write([]byte(chat))
	})
	mux.HandleFunc("/api/embed", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Input []string `json:"input"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		out := make([][]float32, len(in.Input))
		for i := range out {
			out[i] = []float32{float32(i), 1}
		}
		json.NewEncoder(w).Encode(map[string]any{"embeddings": out})
	})
	mux.HandleFunc("/api/show", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Model string `json:"model"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		if in.Model == "qwen3:4b" {
			w.Write([]byte(`{"capabilities":["completion","thinking"]}`))
			return
		}
		w.Write([]byte(`{"capabilities":["completion"]}`))
	})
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
	var thought string
	err := o.Chat(context.Background(), Request{Model: "qwen3:4b"}, func(c Chunk) {
		text += c.Text
		thought += c.Thinking
	})
	if err != nil || text != "Hello" || thought != "hm" {
		t.Fatalf("text=%q thought=%q err=%v", text, thought, err)
	}
	if !lastThink {
		t.Fatal("thinking was not requested from a model that supports it")
	}
}

func TestThinkingIsOnlyAskedFromModelsThatSupportIt(t *testing.T) {
	o := fakeOllama(t, `{"models":[{"name":"qwen3:4b"},{"name":"plain:latest"}]}`, `{"done":true}`+"\n")
	ctx := context.Background()
	if err := o.Chat(ctx, Request{Model: "plain"}, func(Chunk) {}); err != nil || lastThink {
		t.Fatalf("plain model: think=%v err=%v", lastThink, err)
	}
	if err := o.Chat(ctx, Request{Model: "qwen3:4b"}, func(Chunk) {}); err != nil || !lastThink {
		t.Fatalf("thinking model: think=%v err=%v", lastThink, err)
	}
	models, _ := o.Models(ctx)
	if len(models) != 2 || !models[0].Thinking || models[1].Thinking {
		t.Fatalf("models = %+v", models)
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

func TestModelsSkipsCloudModels(t *testing.T) {
	o := fakeOllama(t, `{"models":[{"name":"qwen3:4b","size":100},{"name":"big:latest","remote_host":"https://ollama.com"},{"name":"x:cloud"}]}`, "")
	models, err := o.Models(context.Background())
	if err != nil || len(models) != 1 || models[0].Name != "qwen3:4b" || models[0].Size != 100 {
		t.Fatalf("models = %+v, %v", models, err)
	}
	if _, err := NewOllama("http://127.0.0.1:1").Models(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unreachable: %v", err)
	}
}

func TestEmbed(t *testing.T) {
	o := fakeOllama(t, tags, "")
	vectors, err := o.Embed(context.Background(), []string{"a", "b"})
	if err != nil || len(vectors) != 2 || vectors[1][0] != 1 {
		t.Fatalf("vectors=%v err=%v", vectors, err)
	}
	if _, err := NewOllama("http://127.0.0.1:1").Embed(context.Background(), []string{"a"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unreachable: %v", err)
	}
}
