package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"ollama-gpt/internal/config"
	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

type fakeLLM struct {
	checkErr error
	models   []llm.ModelInfo
	used     *string
}

func (f fakeLLM) Check(context.Context, string) error { return f.checkErr }

func (f fakeLLM) Models(context.Context) ([]llm.ModelInfo, error) {
	if f.checkErr != nil {
		return nil, f.checkErr
	}
	return f.models, nil
}

func (f fakeLLM) Embed(context.Context, []string) ([][]float32, error) {
	return nil, llm.ErrEmbedMissing
}

func (f fakeLLM) Chat(_ context.Context, req llm.Request, on func(llm.Chunk)) error {
	if f.used != nil {
		*f.used = req.Model
	}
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

var installed = []llm.ModelInfo{
	{Name: "qwen3:4b", Size: 2_500_000_000},
	{Name: "qwen3:1.7b", Size: 1_400_000_000},
	{Name: "nomic-embed-text:latest", Size: 274_000_000},
}

func TestModelsAreListedWithoutEmbeddingModels(t *testing.T) {
	h := setup(t, fakeLLM{models: installed})
	w := do(h, "GET", "/api/models", "")
	var out struct {
		Models []llm.ModelInfo `json:"models"`
		Active string          `json:"active"`
	}
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || len(out.Models) != 2 || out.Active != "m" {
		t.Fatalf("models: %d %s", w.Code, w.Body)
	}
	for _, m := range out.Models {
		if strings.Contains(m.Name, "embed") {
			t.Fatalf("embedding model listed: %s", m.Name)
		}
	}
}

func TestChoosingAModelIsSavedAndUsed(t *testing.T) {
	used := ""
	h := setup(t, fakeLLM{models: installed, used: &used})

	if w := do(h, "PUT", "/api/settings/model", `{"model":"not-installed:1b"}`); w.Code != 400 {
		t.Fatalf("unknown model: %d %s", w.Code, w.Body)
	}
	if w := do(h, "PUT", "/api/settings/model", `{"model":"nomic-embed-text:latest"}`); w.Code != 400 {
		t.Fatalf("embedding model accepted: %d", w.Code)
	}
	if w := do(h, "PUT", "/api/settings/model", `{"model":"qwen3:1.7b"}`); w.Code != 204 {
		t.Fatalf("choose: %d %s", w.Code, w.Body)
	}

	var health map[string]any
	json.Unmarshal(do(h, "GET", "/api/health", "").Body.Bytes(), &health)
	if health["model"] != "qwen3:1.7b" {
		t.Fatalf("health model = %v", health["model"])
	}

	do(h, "POST", "/api/conversations", "")
	do(h, "POST", "/api/conversations/1/messages", `{"content":"hello"}`)
	if used != "qwen3:1.7b" {
		t.Fatalf("answer used model %q", used)
	}
	var conv struct{ Messages []storage.Message }
	json.Unmarshal(do(h, "GET", "/api/conversations/1", "").Body.Bytes(), &conv)
	if conv.Messages[1].Model != "qwen3:1.7b" {
		t.Fatalf("saved model = %q", conv.Messages[1].Model)
	}
}

func TestModelsWhenOllamaIsDown(t *testing.T) {
	h := setup(t, fakeLLM{checkErr: llm.ErrUnavailable})
	if w := do(h, "GET", "/api/models", ""); w.Code != 503 || !strings.Contains(w.Body.String(), "Ollama is not running") {
		t.Fatalf("models: %d %s", w.Code, w.Body)
	}
	if w := do(h, "PUT", "/api/settings/model", `{"model":"x"}`); w.Code != 503 {
		t.Fatalf("set model: %d", w.Code)
	}
}

func TestSystemInfoAndDeleteAll(t *testing.T) {
	h := setup(t, fakeLLM{})
	for i := 0; i < 2; i++ {
		do(h, "POST", "/api/conversations", "")
	}
	do(h, "POST", "/api/conversations/1/messages", `{"content":"hello"}`)

	var info map[string]any
	w := do(h, "GET", "/api/system", "")
	json.Unmarshal(w.Body.Bytes(), &info)
	if w.Code != 200 || info["conversations"] != float64(2) || info["messages"] != float64(2) || info["version"] == "" {
		t.Fatalf("system: %d %s", w.Code, w.Body)
	}

	if w = do(h, "DELETE", "/api/conversations", ""); w.Code != 204 {
		t.Fatalf("delete all: %d %s", w.Code, w.Body)
	}
	json.Unmarshal(do(h, "GET", "/api/system", "").Body.Bytes(), &info)
	if info["conversations"] != float64(0) || info["messages"] != float64(0) {
		t.Fatalf("after delete: %v", info)
	}
	if w = do(h, "DELETE", "/api/conversations", "", "Origin", "https://evil.example"); w.Code != 403 {
		t.Fatalf("delete-all from another site: %d", w.Code)
	}
}

func upload(h http.Handler, name, content string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", name)
	part.Write([]byte(content))
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/attachments", &body)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAttachmentUploadAndSend(t *testing.T) {
	h := setup(t, fakeLLM{})
	rec := upload(h, "notes.txt", "The launch date is March 3.")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	var a struct {
		ID     int64  `json:"id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	json.Unmarshal(rec.Body.Bytes(), &a)
	if a.Name != "notes.txt" || a.ID == 0 {
		t.Fatalf("attachment = %+v", a)
	}
	for i := 0; i < 200 && a.Status != "ready"; i++ {
		time.Sleep(10 * time.Millisecond)
		json.Unmarshal(do(h, "GET", "/api/attachments/"+strconv.FormatInt(a.ID, 10), "").Body.Bytes(), &a)
	}
	if a.Status != "ready" {
		t.Fatalf("status = %q", a.Status)
	}

	conv := do(h, "POST", "/api/conversations", "")
	var c struct{ ID int64 }
	json.Unmarshal(conv.Body.Bytes(), &c)
	body := `{"content":"When is the launch?","attachment_ids":[` + strconv.FormatInt(a.ID, 10) + `]}`
	send := do(h, "POST", "/api/conversations/"+strconv.FormatInt(c.ID, 10)+"/messages", body)
	if !strings.Contains(send.Body.String(), "event:sources") || !strings.Contains(send.Body.String(), "notes.txt") {
		t.Fatalf("stream has no sources: %s", send.Body)
	}
	got := do(h, "GET", "/api/conversations/"+strconv.FormatInt(c.ID, 10), "")
	if !strings.Contains(got.Body.String(), `"attachments"`) || !strings.Contains(got.Body.String(), `"sources"`) {
		t.Fatalf("history lacks attachments or sources: %s", got.Body)
	}
	if del := do(h, "DELETE", "/api/attachments/"+strconv.FormatInt(a.ID, 10), ""); del.Code != http.StatusNotFound {
		t.Fatalf("a sent file must not be removable on its own: %d", del.Code)
	}
}

func TestAttachmentUploadProblems(t *testing.T) {
	h := setup(t, fakeLLM{})
	for name, want := range map[string]int{"photo.png": 400, "tool.exe": 400, "empty.txt": 400} {
		content := "x"
		if name == "empty.txt" {
			content = ""
		}
		if rec := upload(h, name, content); rec.Code != want || !strings.Contains(rec.Body.String(), "error") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := do(h, "POST", "/api/attachments", "{}"); rec.Code != http.StatusBadRequest {
		t.Errorf("no file: %d", rec.Code)
	}
}
