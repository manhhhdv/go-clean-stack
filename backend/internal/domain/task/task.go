// Package task holds the task entity and the rules that are true regardless of
// how tasks are stored or served. It imports nothing outside the standard library.
package task

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTitleLength is the longest title allowed, in characters.
const MaxTitleLength = 200

var (
	ErrNotFound      = errors.New("task not found")
	ErrInvalidTitle  = fmt.Errorf("title must be between 1 and %d characters", MaxTitleLength)
	ErrInvalidStatus = errors.New("status must be one of: todo, doing, done")
)

// TransitionError reports a status change the workflow does not allow.
type TransitionError struct{ From, To Status }

func (e *TransitionError) Error() string {
	return fmt.Sprintf("cannot move a task from %s to %s", e.From, e.To)
}

type Status string

const (
	StatusTodo  Status = "todo"
	StatusDoing Status = "doing"
	StatusDone  Status = "done"
)

// transitions is the workflow: work must be started before it can be finished,
// and finished work is reopened into doing.
var transitions = map[Status][]Status{
	StatusTodo:  {StatusDoing},
	StatusDoing: {StatusTodo, StatusDone},
	StatusDone:  {StatusDoing},
}

func ParseStatus(s string) (Status, error) {
	status := Status(s)
	if _, ok := transitions[status]; !ok {
		return "", ErrInvalidStatus
	}
	return status, nil
}

type Task struct {
	ID        string
	Title     string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New creates a task in the todo state.
func New(id, title string, now time.Time) (Task, error) {
	title = strings.TrimSpace(title)
	if n := utf8.RuneCountInString(title); n == 0 || n > MaxTitleLength {
		return Task{}, ErrInvalidTitle
	}
	return Task{ID: id, Title: title, Status: StatusTodo, CreatedAt: now, UpdatedAt: now}, nil
}

// NextStatuses lists the statuses the task can move to from where it is.
func (t Task) NextStatuses() []Status {
	return slices.Clone(transitions[t.Status])
}

// MoveTo changes the status if the workflow allows it.
func (t *Task) MoveTo(to Status, now time.Time) error {
	if !slices.Contains(transitions[t.Status], to) {
		return &TransitionError{From: t.Status, To: to}
	}
	t.Status = to
	t.UpdatedAt = now
	return nil
}
