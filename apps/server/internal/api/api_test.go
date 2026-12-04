package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ollama-gpt/internal/config"
	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

type fakeLLM struct{ checkErr error }

func (f fakeLLM) Check(context.Context, string) error { return f.checkErr }
func (f fakeLLM) Chat(_ context.Context, _ llm.Request, on func(llm.Chunk)) error {
	on(llm.Chunk{Text: "Hi "})
	on(llm.Chunk{Text: "there"})
	return nil
}

func setup(t *testing.T, p llm.Provider) http.Handler {
	t.Helper()
	store, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return New(config.Config{Model: "m", DataDir: t.TempDir()}, store, p)
}

func do(h http.Handler, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		if headers[i] == "Host" {
			req.Host = headers[i+1]
		} else {
			req.Header.Set(headers[i], headers[i+1])
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestConversationFlow(t *testing.T) {
	h := setup(t, fakeLLM{})
	w := do(h, "POST", "/api/conversations", "")
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var c storage.Conversation
	json.Unmarshal(w.Body.Bytes(), &c)

	w = do(h, "POST", "/api/conversations/1/messages", `{"content":"hello"}`)
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("send: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	var events []string
	sc := bufio.NewScanner(w.Body)
	for sc.Scan() {
		if after, ok := strings.CutPrefix(sc.Text(), "event:"); ok {
			events = append(events, strings.TrimSpace(after))
		}
	}
	if got := strings.Join(events, ","); got != "status,status,token,token,done" {
		t.Fatalf("events = %s\n%s", got, w.Body)
	}

	w = do(h, "GET", "/api/conversations/1", "")
	var got struct {
		Conversation storage.Conversation
		Messages     []storage.Message
	}
	json.Unmarshal(w.Body.Bytes(), &got)
	if got.Conversation.Title != "hello" || len(got.Messages) != 2 || got.Messages[1].Content != "Hi there" {
		t.Fatalf("conversation: %s", w.Body)
	}

	if w = do(h, "PATCH", "/api/conversations/1", `{"title":"  "}`); w.Code != 400 {
		t.Fatalf("blank title: %d", w.Code)
	}
	if w = do(h, "PATCH", "/api/conversations/1", `{"title":"Mine"}`); w.Code != 204 {
		t.Fatalf("rename: %d", w.Code)
	}
	if w = do(h, "DELETE", "/api/conversations/1", ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w = do(h, "GET", "/api/conversations/1", ""); w.Code != 404 {
		t.Fatalf("after delete: %d", w.Code)
	}
}

func TestBadRequests(t *testing.T) {
	h := setup(t, fakeLLM{})
	do(h, "POST", "/api/conversations", "")
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/api/conversations/abc", "", 400},
		{"GET", "/api/conversations/0", "", 400},
		{"POST", "/api/conversations/1/messages", `not json`, 400},
		{"POST", "/api/conversations/1/messages", `{"content":"  "}`, 400},
		{"POST", "/api/conversations/9/messages", `{"content":"hi"}`, 404},
		{"POST", "/api/conversations/1/messages", `{"content":"` + strings.Repeat("x", 2<<20) + `"}`, 413},
		{"POST", "/api/messages/5/stop", "", 404},
	} {
		if w := do(h, tc.method, tc.path, tc.body); w.Code != tc.want {
			t.Errorf("%s %s = %d, want %d (%s)", tc.method, tc.path, w.Code, tc.want, w.Body)
		}
	}
}

func TestOtherWebsitesAreRefused(t *testing.T) {
	h := setup(t, fakeLLM{})
	for _, hdr := range [][]string{
		{"Origin", "https://evil.example"},
		{"Origin", "http://localhost:9999"},
		{"Host", "evil.example"},
		{"Host", "evil.example:8080"},
		{"Host", "127.0.0.1.evil.example"},
	} {
		if w := do(h, "GET", "/api/conversations", "", hdr...); w.Code != 403 {
			t.Errorf("%v = %d, want 403", hdr, w.Code)
		}
	}
	for _, hdr := range [][]string{
		{"Origin", "http://localhost:3000"},
		{"Origin", "http://127.0.0.1:8080"},
		{"Host", "localhost:8080"},
		{"Host", "[::1]:8080"},
	} {
		if w := do(h, "GET", "/api/conversations", "", hdr...); w.Code != 200 {
			t.Errorf("%v = %d, want 200", hdr, w.Code)
		}
	}
}

func TestHealth(t *testing.T) {
	h := setup(t, fakeLLM{checkErr: llm.ErrUnavailable})
	w := do(h, "GET", "/api/health", "")
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || out["ready"] != false || !strings.Contains(out["problem"].(string), "Ollama is not running") {
		t.Fatalf("health: %d %s", w.Code, w.Body)
	}
}
