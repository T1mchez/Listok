package domain

import (
	"errors"
	"strings"
)

type Task struct {
	ID, Parent, Title             string
	Due, Plan, Spent, Start, Done int64
}
type Board struct {
	Rev        int
	Tasks      []Task
	PageTitles map[string]string
	Notes      map[string]string // Empty key denotes the general notebook.
}

var ErrInvalid = errors.New("invalid task list")

// Validate enforces a single running timer and one level of subtasks.
func Validate(tasks []Task) error {
	byID := make(map[string]Task, len(tasks))
	running := false
	for _, t := range tasks {
		_, exists := byID[t.ID]
		if exists || t.ID == "" || strings.HasPrefix(t.ID, "page:") || strings.TrimSpace(t.Title) == "" || t.Plan < 0 || t.Spent < 0 || t.Start < 0 || t.Done < 0 {
			return ErrInvalid
		}
		if t.Start != 0 {
			if running || t.Done != 0 {
				return ErrInvalid
			}
			running = true
		}
		byID[t.ID] = t
	}
	for _, t := range tasks {
		if t.Parent == "" {
			continue
		}
		p, ok := byID[t.Parent]
		if !ok || p.Parent != "" || (p.Done != 0 && t.Done == 0) {
			return ErrInvalid
		}
	}
	return nil
}

type NoteChange struct {
	PageID, NewTitle string
	TaskID           string
	Text             string
}

// UpdateNotes keeps the general page and removes notes belonging to deleted tasks.
func (b *Board) UpdateNotes(previous map[string]string, change *NoteChange) error {
	b.Notes = make(map[string]string)
	valid := change == nil || change.TaskID == ""
	for id := range b.PageTitles {
		if text := previous[id]; text != "" {
			b.Notes[id] = text
		}
	}
	if previous[""] != "" {
		b.Notes[""] = previous[""]
	}
	for _, task := range b.Tasks {
		if text := previous[task.ID]; text != "" {
			b.Notes[task.ID] = text
		}
		if change != nil && change.TaskID == task.ID {
			valid = true
		}
	}
	if !valid {
		return ErrInvalid
	}
	if change != nil {
		id := change.TaskID
		if change.PageID != "" {
			id = change.PageID
			if change.TaskID != "" || !strings.HasPrefix(id, "page:") || len(id) <= 5 {
				return ErrInvalid
			}
			_, exists := b.PageTitles[id]
			if change.NewTitle != "" {
				title := strings.TrimSpace(change.NewTitle)
				if exists || title == "" || len([]rune(title)) > 120 {
					return ErrInvalid
				}
				if b.PageTitles == nil {
					b.PageTitles = make(map[string]string)
				}
				b.PageTitles[id] = title
			} else if !exists {
				return ErrInvalid
			}
		} else if change.NewTitle != "" {
			return ErrInvalid
		}
		if change.Text == "" {
			delete(b.Notes, id)
		} else {
			b.Notes[id] = change.Text
		}
	}
	return nil
}
