package usecase

import (
	"errors"
	"listok/internal/domain"
	"maps"
	"slices"
	"sync"
)

var ErrConflict = errors.New("revision conflict")

type Repository interface {
	Load() (domain.Board, error)
	Save(domain.Board) error
}

type Service struct {
	mu    sync.RWMutex
	repo  Repository
	board domain.Board
}

func New(repo Repository) (*Service, error) {
	b, err := repo.Load()
	if err != nil {
		return nil, err
	}
	return &Service{repo: repo, board: b}, nil
}

func (s *Service) Read() domain.Board {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b := s.board
	b.Tasks = slices.Clone(b.Tasks)
	b.PageTitles = maps.Clone(b.PageTitles)
	b.Notes = maps.Clone(b.Notes)
	return b
}

// Replace commits a whole board only if the client's revision is current.
func (s *Service) Replace(next domain.Board, change *domain.NoteChange) (domain.Board, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if next.Rev != s.board.Rev {
		return domain.Board{}, ErrConflict
	}
	if err := domain.Validate(next.Tasks); err != nil {
		return domain.Board{}, err
	}
	next.PageTitles = maps.Clone(s.board.PageTitles)
	if err := next.UpdateNotes(s.board.Notes, change); err != nil {
		return domain.Board{}, err
	}
	next.Rev++
	if err := s.repo.Save(next); err != nil {
		return domain.Board{}, err
	}
	s.board = next
	s.board.PageTitles = maps.Clone(next.PageTitles)
	s.board.Notes = maps.Clone(next.Notes)
	s.board.Tasks = slices.Clone(next.Tasks)
	return next, nil
}
