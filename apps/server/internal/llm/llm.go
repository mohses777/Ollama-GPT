package llm

import (
	"context"
	"errors"
)

var (
	ErrUnavailable  = errors.New("Ollama is not running. Start Ollama and try again.")
	ErrModelMissing = errors.New("The model is not installed.")
	ErrNotLocal     = errors.New("This model runs in the cloud. Only local models are allowed.")
	ErrEmbedMissing = errors.New("The document search model is not installed. Run: ollama pull nomic-embed-text")
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ModelInfo struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Thinking bool   `json:"thinking"`
}

type Request struct {
	Model         string
	Messages      []Message
	ContextTokens int
	MaxTokens     int
}

type Chunk struct {
	Text     string
	Thinking string
}

const EmbedModel = "nomic-embed-text"

type Provider interface {
	Chat(ctx context.Context, req Request, onChunk func(Chunk)) error

	Check(ctx context.Context, model string) error
	Models(ctx context.Context) ([]ModelInfo, error)
	Embed(ctx context.Context, inputs []string) ([][]float32, error)
}
