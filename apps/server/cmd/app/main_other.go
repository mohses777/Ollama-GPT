//go:build !windows

package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"

	"ollama-gpt/internal/app"
	"ollama-gpt/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	a, err := app.Start(ctx, cfg, true)
	if err != nil {
		log.Fatal(err)
	}
	defer a.Close()
	log.Printf("Ollama GPT is running at %s. Press Ctrl+C to stop.", a.URL)
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	exec.Command(opener, a.URL).Start()
	<-ctx.Done()
}
