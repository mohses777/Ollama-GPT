package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Ollama struct {
	baseURL string
	client  *http.Client
}

func NewOllama(baseURL string) *Ollama {

	return &Ollama{baseURL: baseURL, client: &http.Client{
		Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

func (o *Ollama) Check(ctx context.Context, model string) error {
	if strings.HasSuffix(model, "-cloud") || strings.HasSuffix(model, ":cloud") {
		return ErrNotLocal
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	resp, err := o.do(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name       string `json:"name"`
			RemoteHost string `json:"remote_host"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return fmt.Errorf("read Ollama models: %w", err)
	}
	if !strings.Contains(model, ":") {
		model += ":latest"
	}
	for _, m := range tags.Models {
		if strings.EqualFold(m.Name, model) {
			if m.RemoteHost != "" {
				return ErrNotLocal
			}
			return nil
		}
	}
	return fmt.Errorf("%w Run: ollama pull %s", ErrModelMissing, model)
}

func (o *Ollama) Models(ctx context.Context) ([]ModelInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	resp, err := o.do(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name       string `json:"name"`
			Size       int64  `json:"size"`
			RemoteHost string `json:"remote_host"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return nil, fmt.Errorf("read Ollama models: %w", err)
	}
	list := []ModelInfo{}
	for _, m := range tags.Models {
		if m.RemoteHost != "" || strings.HasSuffix(m.Name, "-cloud") || strings.HasSuffix(m.Name, ":cloud") {
			continue
		}
		list = append(list, ModelInfo{Name: m.Name, Size: m.Size, Thinking: o.canThink(ctx, m.Name)})
	}
	return list, nil
}

func (o *Ollama) canThink(ctx context.Context, model string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	body, err := json.Marshal(map[string]string{"model": model})
	if err != nil {
		return false
	}
	resp, err := o.do(ctx, http.MethodPost, "/api/show", body)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var info struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&info); err != nil {
		return false
	}
	for _, c := range info.Capabilities {
		if c == "thinking" {
			return true
		}
	}
	return false
}

func (o *Ollama) Chat(ctx context.Context, req Request, onChunk func(Chunk)) error {
	if err := o.Check(ctx, req.Model); err != nil {
		return err
	}
	think := o.canThink(ctx, req.Model)
	body, err := json.Marshal(map[string]any{
		"model":      req.Model,
		"messages":   req.Messages,
		"stream":     true,
		"think":      think,
		"keep_alive": "10m",
		"options":    map[string]any{"num_ctx": req.ContextTokens, "num_predict": req.MaxTokens},
	})
	if err != nil {
		return err
	}
	resp, err := o.do(ctx, http.MethodPost, "/api/chat", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	dec := json.NewDecoder(resp.Body)
	for {
		var line struct {
			Message struct {
				Content  string `json:"content"`
				Thinking string `json:"thinking"`
			} `json:"message"`
			Done  bool   `json:"done"`
			Error string `json:"error"`
		}
		if err := dec.Decode(&line); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return fmt.Errorf("Ollama stopped before finishing the answer: %w", err)
		}
		if line.Error != "" {
			return fmt.Errorf("Ollama: %s", line.Error)
		}
		if line.Message.Thinking != "" {
			onChunk(Chunk{Thinking: line.Message.Thinking})
		}
		if line.Message.Content != "" {
			onChunk(Chunk{Text: line.Message.Content})
		}
		if line.Done {
			return nil
		}
	}
}

func (o *Ollama) do(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, o.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, ctx.Err()
		}
		return nil, ErrUnavailable
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e)
		if e.Error == "" {
			e.Error = resp.Status
		}
		return nil, fmt.Errorf("Ollama: %s", e.Error)
	}
	return resp, nil
}

func (o *Ollama) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{
		"model":      EmbedModel,
		"input":      inputs,
		"truncate":   true,
		"keep_alive": "5m",
	})
	if err != nil {
		return nil, err
	}
	resp, err := o.do(ctx, http.MethodPost, "/api/embed", body)
	if err != nil {
		if err != ErrUnavailable && strings.Contains(err.Error(), "not found") {
			return nil, ErrEmbedMissing
		}
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("read Ollama embeddings: %w", err)
	}
	if len(out.Embeddings) != len(inputs) {
		return nil, errors.New("Ollama returned the wrong number of embeddings.")
	}
	return out.Embeddings, nil
}
