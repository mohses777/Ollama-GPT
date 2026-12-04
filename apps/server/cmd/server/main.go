package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ollama-gpt/internal/api"
	"ollama-gpt/internal/config"
	"ollama-gpt/internal/llm"
	"ollama-gpt/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.InOneDrive() {
		log.Printf("WARNING: the data folder %s is inside OneDrive, so your conversations may be uploaded", cfg.DataDir)
	}

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	store, err := storage.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	defer store.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	provider := llm.NewOllama(cfg.OllamaURL)
	model := cfg.Model
	if saved, err := store.Setting(ctx, "model"); err == nil && saved != "" {
		model = saved
	}
	srv := &http.Server{
		Handler:           api.New(cfg, store, provider),
		ReadHeaderTimeout: 10 * time.Second,

		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()

	log.Printf("API ready on http://%s (model %s)", listener.Addr(), model)
	log.Printf("Data folder: %s", cfg.DataDir)
	if err := provider.Check(ctx, model); err != nil {
		log.Printf("Chat is not available yet: %v", err)
	}

	select {
	case err := <-failed:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	log.Print("Shutting down")
	timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(timeout)
}
