package httpapi

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"listok/internal/domain"
	"listok/internal/usecase"
	"net/http"
	"time"
)

//go:embed index.html
var page []byte

type Boards interface {
	Read() domain.Board
	Replace(domain.Board, *domain.NoteChange) (domain.Board, error)
}

func New(service Boards, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'")
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.URL.Path != "/api" || r.Header.Get("Authorization") != "Bearer "+key {
			w.WriteHeader(403)
			return
		}
		var b domain.Board
		switch r.Method {
		case "GET":
			b = service.Read()
		case "PUT":
			var input struct {
				Rev   *int
				Tasks *[]domain.Task
				Note  *domain.NoteChange
			}
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
			if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Rev == nil || input.Tasks == nil {
				w.WriteHeader(400)
				return
			}
			var err error
			b, err = service.Replace(domain.Board{Rev: *input.Rev, Tasks: *input.Tasks}, input.Note)
			switch {
			case errors.Is(err, usecase.ErrConflict):
				w.WriteHeader(409)
				return
			case errors.Is(err, domain.ErrInvalid):
				w.WriteHeader(400)
				return
			case err != nil:
				w.WriteHeader(500)
				return
			}
		default:
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			domain.Board
			Now int64
		}{b, time.Now().UnixMilli()})
	})
}
