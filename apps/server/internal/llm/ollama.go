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

func (o *Ollama) Chat(ctx context.Context, req Request, onChunk func(Chunk)) error {
	if err := o.Check(ctx, req.Model); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{
		"model":      req.Model,
		"messages":   req.Messages,
		"stream":     true,
		"think":      false,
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
			onChunk(Chunk{Thinking: true})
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
