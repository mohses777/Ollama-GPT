package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	Addr      string
	DataDir   string
	OllamaURL string
	Model     string

	AddrIsSet bool
}

func Load() (Config, error) {
	dir, err := defaultDataDir()
	if err != nil {
		return Config{}, err
	}
	c := Config{
		Addr:      env("WORKSPACE_ADDR", "127.0.0.1:8080"),
		DataDir:   env("WORKSPACE_DATA_DIR", dir),
		OllamaURL: strings.TrimRight(env("WORKSPACE_OLLAMA_URL", "http://127.0.0.1:11434"), "/"),
		Model:     env("WORKSPACE_MODEL", "qwen3:4b"),
	}
	_, c.AddrIsSet = os.LookupEnv("WORKSPACE_ADDR")
	return c, c.validate()
}

func (c Config) validate() error {
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return fmt.Errorf("WORKSPACE_ADDR: %w", err)
	}
	if !IsLoopback(host) {
		return fmt.Errorf("WORKSPACE_ADDR must be a local address such as 127.0.0.1:8080, got %q", c.Addr)
	}
	u, err := url.Parse(c.OllamaURL)
	if err != nil {
		return fmt.Errorf("WORKSPACE_OLLAMA_URL: %w", err)
	}
	if u.Scheme != "http" || !IsLoopback(u.Hostname()) {
		return fmt.Errorf("WORKSPACE_OLLAMA_URL must be a local http address, got %q", c.OllamaURL)
	}
	return nil
}

func (c Config) InOneDrive() bool {
	root := os.Getenv("OneDrive")
	if root == "" {
		return false
	}
	dir, err := filepath.Abs(c.DataDir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func IsLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func defaultDataDir() (string, error) {

	base := os.Getenv("LOCALAPPDATA")
	if runtime.GOOS != "windows" || base == "" {
		var err error
		if base, err = os.UserConfigDir(); err != nil {
			return "", err
		}
	}
	return filepath.Join(base, "OllamaGPT"), nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
