package usecase

import (
	"errors"
	"listok/internal/domain"
	"testing"
)

type memory struct{ err error }

func (m *memory) Load() (domain.Board, error) { return domain.Board{}, nil }
func (m *memory) Save(domain.Board) error     { return m.err }

func TestCommit(t *testing.T) {
	repo := &memory{errors.New("write failed")}
	s, err := New(repo)
	if err != nil {
		t.Fatal(err)
	}
	b := domain.Board{Tasks: []domain.Task{{ID: "1", Title: "A"}}}
	if _, err = s.Replace(b, nil); err != repo.err || s.Read().Rev != 0 {
		t.Fatal("failed commit")
	}
	repo.err = nil
	results := make(chan error, 2)
	for range 2 {
		go func() { _, e := s.Replace(b, nil); results <- e }()
	}
	counts := map[error]int{}
	for range 2 {
		counts[<-results]++
	}
	if counts[nil] != 1 || counts[ErrConflict] != 1 || s.Read().Rev != 1 {
		t.Fatal(counts)
	}
	b.Tasks[0].Title = "changed"
	if s.Read().Tasks[0].Title != "A" {
		t.Fatal("shared task slice")
	}
}

func TestNotes(t *testing.T) {
	s, err := New(&memory{})
	if err != nil {
		t.Fatal(err)
	}
	b := domain.Board{Tasks: []domain.Task{{ID: "a", Title: "A"}}}
	for _, change := range []*domain.NoteChange{{Text: "general"}, {TaskID: "a", Text: "private"}, nil} {
		b, err = s.Replace(b, change)
		if err != nil {
			t.Fatal(err)
		}
	}
	if b.Notes["a"] != "private" {
		t.Fatal(b)
	}
	b.Tasks = nil
	b, err = s.Replace(b, nil)
	if err != nil || len(b.Notes) != 1 || b.Notes[""] != "general" {
		t.Fatal(b, err)
	}
	if _, err = s.Replace(b, &domain.NoteChange{TaskID: "a", Text: "orphan"}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
func TestIndependentPage(t *testing.T) {
	s, err := New(&memory{})
	if err != nil {
		t.Fatal(err)
	}
	b := domain.Board{}
	for _, c := range []*domain.NoteChange{{Text: "general"}, {PageID: "page:1", NewTitle: "Ideas"}, {PageID: "page:2", NewTitle: "Plans"}, {PageID: "page:1", Text: "first"}, nil} {
		b, err = s.Replace(b, c)
		if err != nil {
			t.Fatal(err)
		}
	}
	if b.Notes[""] != "general" || b.Notes["page:1"] != "first" || b.PageTitles["page:2"] != "Plans" {
		t.Fatal(b)
	}
	if _, err = s.Replace(b, &domain.NoteChange{PageID: "page:1", NewTitle: "overwrite"}); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
