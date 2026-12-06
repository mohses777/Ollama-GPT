//go:build windows

package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"

	"ollama-gpt/internal/app"
	"ollama-gpt/internal/config"
)

//go:embed app.ico
var icon []byte

var scale = 1.0

const (
	title        = "Ollama GPT"
	mutexName    = `Local\OllamaGPTDesktop`
	errorAlready = 183
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procMessageBox  = user32.NewProc("MessageBoxW")
	procFindWindow  = user32.NewProc("FindWindowW")
	procShowWindow  = user32.NewProc("ShowWindow")
	procForeground  = user32.NewProc("SetForegroundWindow")
	procMetrics     = user32.NewProc("GetSystemMetrics")
	procSetDPI      = user32.NewProc("SetProcessDpiAwarenessContext")
	procSystemDPI   = user32.NewProc("GetDpiForSystem")
	procLoadImage   = user32.NewProc("LoadImageW")
	procSendMessage = user32.NewProc("SendMessageW")
	procCreateMutex = kernel32.NewProc("CreateMutexW")
)

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func message(text string, icon uintptr) {
	procMessageBox.Call(0, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16(title))), icon)
}

func alreadyRunning() bool {
	_, _, lastErr := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(utf16(mutexName))))
	if !errors.Is(lastErr, syscall.Errno(errorAlready)) {
		return false
	}
	if hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(utf16(title)))); hwnd != 0 {
		procShowWindow.Call(hwnd, 9)
		procForeground.Call(hwnd)
	}
	return true
}

func makeDPIAware() float64 {
	const perMonitorV2 = ^uintptr(3)
	procSetDPI.Call(perMonitorV2)
	dpi, _, _ := procSystemDPI.Call()
	if dpi < 96 {
		return 1
	}
	return float64(dpi) / 96
}

func windowSize() (uint, uint) {
	width, height := 1280*scale, 820*scale
	cx, _, _ := procMetrics.Call(0)
	cy, _, _ := procMetrics.Call(1)
	if cx > 0 && width > float64(cx)*0.9 {
		width = float64(cx) * 0.9
	}
	if cy > 0 && height > float64(cy)*0.85 {
		height = float64(cy) * 0.85
	}
	return uint(width), uint(height)
}

func main() {
	scale = makeDPIAware()
	if err := run(); err != nil {
		message(fmt.Sprintf("Ollama GPT could not start.\n\n%v", err), 0x10)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if alreadyRunning() {
		return nil
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	if f, err := os.OpenFile(filepath.Join(cfg.DataDir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err == nil {
		defer f.Close()
		log.SetOutput(f)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	a, err := app.Start(ctx, cfg, true)
	if err != nil {
		return err
	}
	defer a.Close()
	log.Printf("Ollama GPT ready on %s (data folder %s)", a.URL, cfg.DataDir)

	width, height := windowSize()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(cfg.DataDir, "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  width,
			Height: height,
			Center: true,
		},
	})
	if w == nil {
		log.Print("WebView2 is not available; using the browser")
		return inBrowser(ctx, a)
	}
	defer w.Destroy()
	setIcon(uintptr(w.Window()), filepath.Join(cfg.DataDir, "app.ico"))
	w.SetSize(int(width), int(height), webview2.HintNone)
	w.Navigate(a.URL)
	go func() {
		select {
		case err := <-a.Failed():
			if !errors.Is(err, http.ErrServerClosed) {
				log.Printf("server stopped: %v", err)
			}
		case <-ctx.Done():
		}
		w.Terminate()
	}()
	w.Run()
	log.Print("window closed")
	return nil
}

func inBrowser(ctx context.Context, a *app.App) error {
	if err := openBrowser(a.URL); err != nil {
		return err
	}
	message("Ollama GPT is running in your web browser at "+a.URL+".\n\nClick OK to stop it.", 0x40)
	return nil
}

func setIcon(window uintptr, path string) {
	if window == 0 || os.WriteFile(path, icon, 0o600) != nil {
		return
	}
	const (
		imageIcon      = 1
		loadFromFile   = 0x10
		setIconMessage = 0x80
		iconSmall      = 0
		iconBig        = 1
		smallW, smallH = 16, 16
		bigW, bigH     = 32, 32
	)
	for _, size := range []struct{ kind, w, h uintptr }{{iconSmall, smallW, smallH}, {iconBig, bigW, bigH}} {
		handle, _, _ := procLoadImage.Call(0, uintptr(unsafe.Pointer(utf16(path))), imageIcon, size.w, size.h, loadFromFile)
		if handle != 0 {
			procSendMessage.Call(window, setIconMessage, size.kind, handle)
		}
	}
}
