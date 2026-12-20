package httpapi_test

import (
	"listok/internal/adapter/httpapi"
	"listok/internal/adapter/jsonfile"
	"listok/internal/usecase"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSync(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), []byte(`{"Rev":2,"Tasks":null,"Now":12}`), 0600); err != nil {
		t.Fatal(err)
	}
	repo := jsonfile.Store{Dir: dir}
	s, err := usecase.New(repo)
	if err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(s, "secret")
	put := `{"Rev":2,"Tasks":[{"ID":"a","Title":"Листок","Start":123}]}`
	for _, tc := range []struct {
		method, body, key string
		code              int
	}{
		{"GET", "", "", 403}, {"GET", "", "secret", 200}, {"PUT", "{}", "secret", 400}, {"PUT", put, "secret", 200}, {"PUT", put, "secret", 409},
	} {
		r := httptest.NewRequest(tc.method, "/api", strings.NewReader(tc.body))
		r.Header.Set("Authorization", "Bearer "+tc.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%+v got %d", tc, w.Code)
		}
	}
	b, err := repo.Load()
	if err != nil || b.Rev != 3 || len(b.Tasks) != 1 || b.Tasks[0].Start != 123 {
		t.Fatal(b, err)
	}
}
