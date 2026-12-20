package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

func dataDir() (string, error) {
	exe, err := os.Executable()
	return filepath.Join(filepath.Dir(exe), "data"), err
}

func showError(message string) {
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString("Листок")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 16)
}

func window(url, dir string) error {
	w := webview.NewWithOptions(webview.WebViewOptions{
		DataPath: filepath.Join(dir, "WebView2"), AutoFocus: true,
		WindowOptions: webview.WindowOptions{Title: "Листок", Width: 1080, Height: 760, Center: true},
	})
	if w == nil {
		return errors.New("Не удалось открыть окно. Проверьте наличие Microsoft Edge WebView2 Runtime.")
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	return nil
}
