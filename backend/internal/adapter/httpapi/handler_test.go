package httpapi_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manhhhdv/go-clean-stack/backend/internal/adapter/httpapi"
	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
)

// stubService returns the same task and error from every use case.
type stubService struct {
	task task.Task
	err  error
}

func (s stubService) Create(context.Context, string) (task.Task, error) { return s.task, s.err }
func (s stubService) List(context.Context) ([]task.Task, error)         { return nil, s.err }
func (s stubService) Move(context.Context, string, string) (task.Task, error) {
	return s.task, s.err
}

func TestAPI(t *testing.T) {
	const moveBody = `{"status":"done"}`
	tests := map[string]struct {
		method, path, body string
		svc                stubService
		pingErr            error
		wantStatus         int
		wantBody           string
	}{
		"empty list is an array": {method: "GET", path: "/api/tasks", wantStatus: 200, wantBody: "[]"},
		"create": {
			method: "POST", path: "/api/tasks", body: `{"title":"a"}`,
			svc: stubService{task: task.Task{ID: "1", Title: "a", Status: task.StatusTodo}}, wantStatus: 201, wantBody: `"status":"todo","nextStatuses":["doing"]`,
		},
		"malformed body":      {method: "POST", path: "/api/tasks", body: `{`, wantStatus: 400, wantBody: "not valid JSON"},
		"unknown field":       {method: "POST", path: "/api/tasks", body: `{"name":"a"}`, wantStatus: 400, wantBody: "not valid JSON"},
		"invalid title":       {method: "POST", path: "/api/tasks", body: `{"title":""}`, svc: stubService{err: task.ErrInvalidTitle}, wantStatus: 422, wantBody: "title must be"},
		"missing task":        {method: "PATCH", path: "/api/tasks/1", body: moveBody, svc: stubService{err: task.ErrNotFound}, wantStatus: 404, wantBody: "not found"},
		"rejected transition": {method: "PATCH", path: "/api/tasks/1", body: moveBody, svc: stubService{err: &task.TransitionError{From: "todo", To: "done"}}, wantStatus: 409, wantBody: "from todo to done"},
		"hides internals":     {method: "GET", path: "/api/tasks", svc: stubService{err: errors.New("password=hunter2")}, wantStatus: 500, wantBody: `{"error":"internal error"}`},
		"healthy":             {method: "GET", path: "/healthz", wantStatus: 200, wantBody: "ok"},
		"unhealthy":           {method: "GET", path: "/healthz", pingErr: errors.New("down"), wantStatus: 503, wantBody: "database unavailable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ping := func(context.Context) error { return tt.pingErr }
			h := httpapi.New(tt.svc, ping, slog.New(slog.DiscardHandler))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("got %d %s, want %d containing %s", rec.Code, rec.Body, tt.wantStatus, tt.wantBody)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q", ct)
			}
		})
	}
}
