package service

import (
	"context"
	"errors"

	"example.com/todos/internal/model"
)

var (
	ErrNotFound = errors.New("not found")
	ErrBadInput = errors.New("invalid input")
)

const titleMaxLength = 200

type TodoRepository interface {
	Create(ctx context.Context, in model.TodoInput) (model.Todo, error)
	List(ctx context.Context) ([]model.Todo, error)
	Get(ctx context.Context, id int64) (model.Todo, bool, error)
	Update(ctx context.Context, id int64, in model.TodoInput) (model.Todo, bool, error)
	Delete(ctx context.Context, id int64) (bool, error)
}

type TodoService struct {
	repo TodoRepository
}

func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) validateInput(in model.TodoInput) error {
	if len(in.Title) == 0 {
		return ErrBadInput
	}
	if len(in.Title) > titleMaxLength {
		return ErrBadInput
	}
	return nil
}

func (s *TodoService) Create(ctx context.Context, in model.TodoInput) (model.Todo, error) {
	if err := s.validateInput(in); err != nil {
		return model.Todo{}, err
	}
	return s.repo.Create(ctx, in)
}

func (s *TodoService) List(ctx context.Context) ([]model.Todo, error) {
	return s.repo.List(ctx)
}

func (s *TodoService) Get(ctx context.Context, id int64) (model.Todo, error) {
	td, ok, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Todo{}, err
	}
	if !ok {
		return model.Todo{}, ErrNotFound
	}
	return td, nil
}

func (s *TodoService) Update(ctx context.Context, id int64, in model.TodoInput) (model.Todo, error) {
	if err := s.validateInput(in); err != nil {
		return model.Todo{}, err
	}
	td, ok, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return model.Todo{}, err
	}
	if !ok {
		return model.Todo{}, ErrNotFound
	}
	return td, nil
}

func (s *TodoService) Delete(ctx context.Context, id int64) error {
	ok, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}
