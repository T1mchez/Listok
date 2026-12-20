package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"runtime"
	"time"

	"listok/internal/bootstrap"
)

func init() { runtime.LockOSThread() }

func main() {
	if err := run(); err != nil {
		showError(err.Error())
	}
}

func run() error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	// Use the web version's port to exclude simultaneous writers to the same file.
	ln, err := net.Listen("tcp4", "127.0.0.1:8765")
	if err != nil {
		return errors.New("Порт 8765 занят. Закройте запущенную копию Листка или его веб-сервер и повторите запуск.")
	}
	defer ln.Close()
	handler, key, err := bootstrap.Open(dir)
	if err != nil {
		return err
	}
	server := http.Server{Handler: handler, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	go server.Serve(ln)
	err = window("http://"+ln.Addr().String()+"/#"+key, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return errors.Join(err, server.Shutdown(ctx))
}
