package jsonfile

import (
	"encoding/json"
	"listok/internal/domain"
	"os"
	"path/filepath"
)

type Store struct{ Dir string }

func (s Store) Load() (domain.Board, error) {
	var b domain.Board
	data, err := os.ReadFile(filepath.Join(s.Dir, "tasks.json"))
	if os.IsNotExist(err) {
		return b, nil
	}
	if err != nil {
		return b, err
	}
	err = json.Unmarshal(data, &b)
	return b, err
}

func (s Store) Save(b domain.Board) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.Dir, "tasks.tmp")
	if err = os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.Dir, "tasks.json"))
}
