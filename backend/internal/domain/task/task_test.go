package task_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestNewValidatesTitle(t *testing.T) {
	tests := map[string]struct {
		title   string
		want    string
		wantErr error
	}{
		"trims spaces":             {title: "  Write docs ", want: "Write docs"},
		"rejects blank":            {title: "   ", wantErr: task.ErrInvalidTitle},
		"counts characters":        {title: strings.Repeat("ệ", 200), want: strings.Repeat("ệ", 200)},
		"rejects over the maximum": {title: strings.Repeat("a", 201), wantErr: task.ErrInvalidTitle},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := task.New("id", tt.title, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil && (got.Title != tt.want || got.Status != task.StatusTodo) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestMoveToFollowsWorkflow(t *testing.T) {
	tests := []struct {
		from, to task.Status
		allowed  bool
	}{
		{task.StatusTodo, task.StatusDoing, true},
		{task.StatusTodo, task.StatusDone, false},
		{task.StatusTodo, task.StatusTodo, false},
		{task.StatusDoing, task.StatusTodo, true},
		{task.StatusDoing, task.StatusDone, true},
		{task.StatusDone, task.StatusDoing, true},
		{task.StatusDone, task.StatusTodo, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+" to "+string(tt.to), func(t *testing.T) {
			tk := task.Task{Status: tt.from}
			err := tk.MoveTo(tt.to, now)
			if tt.allowed {
				if err != nil || tk.Status != tt.to || !tk.UpdatedAt.Equal(now) {
					t.Fatalf("task = %+v, err = %v", tk, err)
				}
				return
			}
			var transition *task.TransitionError
			if !errors.As(err, &transition) {
				t.Fatalf("err = %v, want TransitionError", err)
			}
			if tk.Status != tt.from {
				t.Fatalf("status changed to %s on a rejected move", tk.Status)
			}
		})
	}
}
