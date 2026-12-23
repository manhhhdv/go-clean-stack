// Package tasks contains the application's task use cases. It owns the
// Repository port; adapters implement it.
package tasks

import (
	"context"
	"time"

	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
)

// ListLimit caps how many tasks List returns.
const ListLimit = 100

// Repository is what the use cases need from storage.
type Repository interface {
	Create(ctx context.Context, t task.Task) error
	// List returns up to limit tasks, newest first.
	List(ctx context.Context, limit int) ([]task.Task, error)
	// Update loads a task, applies fn and saves the result atomically, so
	// concurrent updates cannot skip a workflow rule. If fn returns an error,
	// nothing is saved and that error is returned. It returns task.ErrNotFound
	// when id does not exist.
	Update(ctx context.Context, id string, fn func(*task.Task) error) (task.Task, error)
}

type Service struct {
	repo  Repository
	newID func() string
	now   func() time.Time
}

func NewService(repo Repository, newID func() string, now func() time.Time) *Service {
	return &Service{repo: repo, newID: newID, now: now}
}

func (s *Service) Create(ctx context.Context, title string) (task.Task, error) {
	t, err := task.New(s.newID(), title, s.now())
	if err != nil {
		return task.Task{}, err
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return task.Task{}, err
	}
	return t, nil
}

func (s *Service) List(ctx context.Context) ([]task.Task, error) {
	return s.repo.List(ctx, ListLimit)
}

func (s *Service) Move(ctx context.Context, id, status string) (task.Task, error) {
	to, err := task.ParseStatus(status)
	if err != nil {
		return task.Task{}, err
	}
	return s.repo.Update(ctx, id, func(t *task.Task) error {
		return t.MoveTo(to, s.now())
	})
}
