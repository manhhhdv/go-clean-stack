// Package postgres implements the use case ports on PostgreSQL.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
	"github.com/manhhhdv/go-clean-stack/backend/internal/usecase/tasks"
)

const taskColumns = `id::text, title, status, created_at, updated_at`

type TaskRepository struct{ pool *pgxpool.Pool }

var _ tasks.Repository = (*TaskRepository)(nil)

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, t task.Task) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
		t.ID, t.Title, t.Status, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *TaskRepository) List(ctx context.Context, limit int) ([]task.Task, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+taskColumns+` FROM tasks ORDER BY created_at DESC, id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanTask)
}

func (r *TaskRepository) Update(ctx context.Context, id string, fn func(*task.Task) error) (task.Task, error) {
	// An id that is not a UUID cannot exist, and would be a query error below.
	if _, err := uuid.Parse(id); err != nil {
		return task.Task{}, task.ErrNotFound
	}
	var t task.Task
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// FOR UPDATE makes concurrent updates of this task wait their turn.
		rows, err := tx.Query(ctx, `SELECT `+taskColumns+` FROM tasks WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		t, err = pgx.CollectExactlyOneRow(rows, scanTask)
		if errors.Is(err, pgx.ErrNoRows) {
			return task.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := fn(&t); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE tasks SET title = $2, status = $3, updated_at = $4 WHERE id = $1`,
			t.ID, t.Title, t.Status, t.UpdatedAt)
		return err
	})
	if err != nil {
		return task.Task{}, err
	}
	return t, nil
}

func scanTask(row pgx.CollectableRow) (task.Task, error) {
	var t task.Task
	err := row.Scan(&t.ID, &t.Title, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	t.CreatedAt, t.UpdatedAt = t.CreatedAt.UTC(), t.UpdatedAt.UTC()
	return t, err
}
