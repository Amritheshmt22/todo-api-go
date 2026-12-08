// Package store keeps todos in memory and can save them to a JSON file.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Todo is one task.
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	// ErrNotFound means no todo has that id.
	ErrNotFound = errors.New("todo not found")
	// ErrInvalid means the title is empty or too long.
	ErrInvalid = errors.New("title must be 1 to 200 characters")
)

// Store is safe for use from many goroutines.
type Store struct {
	mu     sync.RWMutex
	items  map[int]Todo
	nextID int
	now    func() time.Time
}

// New returns an empty store.
func New() *Store {
	return &Store{items: map[int]Todo{}, nextID: 1, now: time.Now}
}

func validTitle(t string) (string, bool) {
	t = strings.TrimSpace(t)
	return t, len(t) >= 1 && len(t) <= 200
}

// Create adds a todo.
func (s *Store) Create(title string) (Todo, error) {
	title, ok := validTitle(title)
	if !ok {
		return Todo{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Todo{ID: s.nextID, Title: title, CreatedAt: s.now().UTC()}
	s.items[t.ID] = t
	s.nextID++
	return t, nil
}

// Get returns one todo.
func (s *Store) Get(id int) (Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

// List returns todos ordered by id. If done is not nil, only matching todos are returned.
func (s *Store) List(done *bool) []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Todo, 0, len(s.items))
	for _, t := range s.items {
		if done == nil || t.Done == *done {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Update changes the title and/or done flag. A nil argument leaves that field alone.
func (s *Store) Update(id int, title *string, done *bool) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	if title != nil {
		v, ok := validTitle(*title)
		if !ok {
			return Todo{}, ErrInvalid
		}
		t.Title = v
	}
	if done != nil {
		t.Done = *done
	}
	s.items[id] = t
	return t, nil
}

// Delete removes a todo.
func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

// Save writes all todos to a JSON file.
func (s *Store) Save(path string) error {
	data, err := json.MarshalIndent(s.List(nil), "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path) // atomic replace, so a crash cannot leave half a file
}

// Load reads todos from a JSON file. A missing file is not an error.
func (s *Store) Load(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var list []Todo
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items, s.nextID = map[int]Todo{}, 1
	for _, t := range list {
		s.items[t.ID] = t
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}
	return nil
}
