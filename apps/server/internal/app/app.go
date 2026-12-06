package app

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"ollama-gpt/internal/api"
	"ollama-gpt/internal/config"
	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

type App struct {
	URL    string
	Config config.Config
	Model  string

	store    *storage.Store
	server   *http.Server
	provider *llm.Ollama
	failed   chan error
}

func Start(ctx context.Context, cfg config.Config, fallbackPort bool) (*App, error) {
	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil && fallbackPort && !cfg.AddrIsSet {
		listener, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return nil, err
	}
	store, err := storage.Open(cfg.DataDir)
	if err != nil {
		listener.Close()
		return nil, err
	}

	provider := llm.NewOllama(cfg.OllamaURL)
	model := cfg.Model
	if saved, err := store.Setting(ctx, "model"); err == nil && saved != "" {
		model = saved
	}
	a := &App{
		URL:      "http://" + listener.Addr().String(),
		Config:   cfg,
		Model:    model,
		store:    store,
		provider: provider,
		failed:   make(chan error, 1),
		server: &http.Server{
			Handler:           api.New(cfg, store, provider),
			ReadHeaderTimeout: 10 * time.Second,
			BaseContext:       func(net.Listener) context.Context { return ctx },
		},
	}
	go func() { a.failed <- a.server.Serve(listener) }()
	return a, nil
}

func (a *App) CheckOllama(ctx context.Context) error {
	return a.provider.Check(ctx, a.Model)
}

func (a *App) Failed() <-chan error { return a.failed }

func (a *App) Close() error {
	timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := a.server.Shutdown(timeout)
	if cerr := a.store.Close(); err == nil {
		err = cerr
	}
	return err
}

func Run(ctx context.Context, cfg config.Config) error {
	if cfg.InOneDrive() {
		log.Printf("WARNING: the data folder %s is inside OneDrive, so your conversations may be uploaded", cfg.DataDir)
	}
	a, err := Start(ctx, cfg, false)
	if err != nil {
		return err
	}
	log.Printf("API ready on %s (model %s)", a.URL, a.Model)
	log.Printf("Data folder: %s", cfg.DataDir)
	if err := a.CheckOllama(ctx); err != nil {
		log.Printf("Chat is not available yet: %v", err)
	}
	select {
	case err := <-a.Failed():
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	log.Print("Shutting down")
	return a.Close()
}
