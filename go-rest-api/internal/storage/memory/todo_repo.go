package memory

import (
	"context"
	"sync"
	"time"

	"example.com/todos/internal/model"
)

type Store struct {
	mu     sync.RWMutex
	data   map[int64]model.Todo
	nextID int64
}

func New() *Store {
	return &Store{
		data:   make(map[int64]model.Todo),
		nextID: 1,
	}
}

func (s *Store) Create(ctx context.Context, in model.TodoInput) (model.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.nextID
	s.nextID++

	now := time.Now().UTC()
	done := false
	if in.Done != nil {
		done = *in.Done
	}

	td := model.Todo{
		ID:        id,
		Title:     in.Title,
		Done:      done,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.data[id] = td
	return td, nil
}

func (s *Store) List(ctx context.Context) ([]model.Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Todo, 0, len(s.data))
	for _, t := range s.data {
		out = append(out, t)
	}
	return out, nil
}

func (s *Store) Get(ctx context.Context, id int64) (model.Todo, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	td, ok := s.data[id]
	return td, ok, nil
}

func (s *Store) Update(ctx context.Context, id int64, in model.TodoInput) (model.Todo, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.data[id]
	if !ok {
		return model.Todo{}, false, nil
	}
	td.Title = in.Title
	if in.Done != nil {
		td.Done = *in.Done
	}
	td.UpdatedAt = time.Now().UTC()
	s.data[id] = td
	return td, true, nil
}

func (s *Store) Delete(ctx context.Context, id int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[id]; !ok {
		return false, nil
	}
	delete(s.data, id)
	return true, nil
}
