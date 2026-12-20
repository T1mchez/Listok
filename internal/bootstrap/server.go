// Package bootstrap wires the persistent board to the embedded HTTP interface.
package bootstrap

import (
	"crypto/rand"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"listok/internal/adapter/httpapi"
	"listok/internal/adapter/jsonfile"
	"listok/internal/usecase"
)

func Open(dir string) (http.Handler, string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, "", err
	}
	path := filepath.Join(dir, "key")
	key, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		key = []byte(rand.Text())
		err = os.WriteFile(path, key, 0600)
	}
	if err != nil {
		return nil, "", err
	}
	if len(key) < 20 {
		return nil, "", errors.New("invalid key")
	}
	service, err := usecase.New(jsonfile.Store{Dir: dir})
	if err != nil {
		return nil, "", err
	}
	return httpapi.New(service, string(key)), string(key), nil
}
