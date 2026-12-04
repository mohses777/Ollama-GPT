package config

import "testing"

func TestValidateRefusesRemoteAddresses(t *testing.T) {
	ok := Config{Addr: "127.0.0.1:8080", OllamaURL: "http://localhost:11434"}
	if err := ok.validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []Config{
		{Addr: "0.0.0.0:8080", OllamaURL: "http://127.0.0.1:11434"},
		{Addr: ":8080", OllamaURL: "http://127.0.0.1:11434"},
		{Addr: "192.168.1.5:8080", OllamaURL: "http://127.0.0.1:11434"},
		{Addr: "127.0.0.1:8080", OllamaURL: "http://example.com:11434"},
		{Addr: "127.0.0.1:8080", OllamaURL: "https://127.0.0.1:11434"},
		{Addr: "127.0.0.1:8080", OllamaURL: "http://127.0.0.1.evil.com"},
	} {
		if err := c.validate(); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}

func TestInOneDrive(t *testing.T) {
	t.Setenv("OneDrive", `C:\Users\me\OneDrive`)
	if (Config{DataDir: `C:\Users\me\OneDrive\Documents\data`}).InOneDrive() == false && isWindows() {
		t.Error("data inside OneDrive not detected")
	}
	if (Config{DataDir: `C:\Users\me\AppData\Local\x`}).InOneDrive() {
		t.Error("data outside OneDrive flagged")
	}
}
