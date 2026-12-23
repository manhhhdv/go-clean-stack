package tasks_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
	"github.com/manhhhdv/go-clean-stack/backend/internal/usecase/tasks"
)

// memoryRepo is an in-memory Repository: the use cases run without a database.
type memoryRepo map[string]task.Task

func (r memoryRepo) Create(_ context.Context, t task.Task) error {
	r[t.ID] = t
	return nil
}

func (r memoryRepo) List(context.Context, int) ([]task.Task, error) {
	var out []task.Task
	for _, t := range r {
		out = append(out, t)
	}
	return out, nil
}

func (r memoryRepo) Update(_ context.Context, id string, fn func(*task.Task) error) (task.Task, error) {
	t, ok := r[id]
	if !ok {
		return task.Task{}, task.ErrNotFound
	}
	if err := fn(&t); err != nil {
		return task.Task{}, err
	}
	r[id] = t
	return t, nil
}

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func newService(repo tasks.Repository) *tasks.Service {
	return tasks.NewService(repo, func() string { return "id-1" }, func() time.Time { return now })
}

func TestCreateStoresTask(t *testing.T) {
	repo := memoryRepo{}
	got, err := newService(repo).Create(context.Background(), "Write docs")
	if err != nil {
		t.Fatal(err)
	}
	if repo["id-1"] != got || got.Title != "Write docs" || !got.CreatedAt.Equal(now) {
		t.Fatalf("stored %+v, returned %+v", repo["id-1"], got)
	}
}

func TestCreateRejectsInvalidTitleWithoutStoring(t *testing.T) {
	repo := memoryRepo{}
	if _, err := newService(repo).Create(context.Background(), ""); !errors.Is(err, task.ErrInvalidTitle) {
		t.Fatalf("err = %v", err)
	}
	if len(repo) != 0 {
		t.Fatal("an invalid task was stored")
	}
}

func TestMove(t *testing.T) {
	repo := memoryRepo{"id-1": {ID: "id-1", Title: "Write docs", Status: task.StatusTodo}}
	svc := newService(repo)
	ctx := context.Background()

	if _, err := svc.Move(ctx, "id-1", "nope"); !errors.Is(err, task.ErrInvalidStatus) {
		t.Fatalf("invalid status: err = %v", err)
	}
	if _, err := svc.Move(ctx, "missing", "doing"); !errors.Is(err, task.ErrNotFound) {
		t.Fatalf("missing task: err = %v", err)
	}
	var transition *task.TransitionError
	if _, err := svc.Move(ctx, "id-1", "done"); !errors.As(err, &transition) {
		t.Fatalf("skipped step: err = %v", err)
	}
	if got, err := svc.Move(ctx, "id-1", "doing"); err != nil || got.Status != task.StatusDoing {
		t.Fatalf("allowed move: task = %+v, err = %v", got, err)
	}
}
