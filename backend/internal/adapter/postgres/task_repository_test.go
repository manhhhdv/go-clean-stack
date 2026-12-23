package postgres_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/manhhhdv/go-clean-stack/backend/internal/adapter/postgres"
	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
)

// newRepo connects to TEST_DATABASE_URL and works in a schema of its own, which
// it drops afterwards, so existing data in that database is never touched.
func newRepo(t *testing.T) *postgres.TaskRepository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + uuid.NewString()
	cfg.ConnConfig.RuntimeParams["search_path"] = `"` + schema + `"`
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Error(err)
		}
	})
	// Migrating twice checks that a restart is harmless.
	for range 2 {
		if err := postgres.Migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	return postgres.NewTaskRepository(pool)
}

func newTask(t *testing.T, title string, at time.Time) task.Task {
	t.Helper()
	tk, err := task.New(uuid.NewString(), title, at)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestCreateAndListNewestFirst(t *testing.T) {
	repo, ctx := newRepo(t), context.Background()
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	first, second, third := newTask(t, "1", start), newTask(t, "2", start.Add(time.Second)), newTask(t, "3", start.Add(2*time.Second))
	for _, tk := range []task.Task{second, first, third} {
		if err := repo.Create(ctx, tk); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != third || got[1] != second {
		t.Fatalf("got %+v", got)
	}
}

func TestUpdate(t *testing.T) {
	repo, ctx := newRepo(t), context.Background()
	tk := newTask(t, "a", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if err := repo.Create(ctx, tk); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{uuid.NewString(), "not-a-uuid"} {
		if _, err := repo.Update(ctx, id, func(*task.Task) error { return nil }); !errors.Is(err, task.ErrNotFound) {
			t.Fatalf("id %s: err = %v", id, err)
		}
	}

	refused := errors.New("refused")
	_, err := repo.Update(ctx, tk.ID, func(t *task.Task) error {
		t.Title = "changed"
		return refused
	})
	if !errors.Is(err, refused) {
		t.Fatalf("err = %v", err)
	}
	if got, _ := repo.List(ctx, 1); got[0] != tk {
		t.Fatalf("a refused update was saved: %+v", got[0])
	}
}

func TestConcurrentMovesApplyOnce(t *testing.T) {
	repo, ctx := newRepo(t), context.Background()
	tk := newTask(t, "a", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if err := repo.Create(ctx, tk); err != nil {
		t.Fatal(err)
	}
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = repo.Update(ctx, tk.ID, func(t *task.Task) error {
				return t.MoveTo(task.StatusDoing, tk.CreatedAt)
			})
		})
	}
	wg.Wait()
	succeeded := 0
	for _, err := range errs {
		var transition *task.TransitionError
		switch {
		case err == nil:
			succeeded++
		case !errors.As(err, &transition):
			t.Fatal(err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("%d moves succeeded, want 1", succeeded)
	}
}
