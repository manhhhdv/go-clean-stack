// Package httpapi exposes the use cases as a JSON API over net/http.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/manhhhdv/go-clean-stack/backend/internal/domain/task"
)

const maxBodyBytes = 64 << 10

// TaskService is the part of the use case layer this adapter calls.
type TaskService interface {
	Create(ctx context.Context, title string) (task.Task, error)
	List(ctx context.Context) ([]task.Task, error)
	Move(ctx context.Context, id, status string) (task.Task, error)
}

type handler struct {
	tasks TaskService
	ping  func(context.Context) error
	log   *slog.Logger
}

// New returns the API's routes. ping reports whether the service's
// dependencies are reachable.
func New(tasks TaskService, ping func(context.Context) error, log *slog.Logger) http.Handler {
	h := &handler{tasks: tasks, ping: ping, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /api/tasks", h.list)
	mux.HandleFunc("POST /api/tasks", h.create)
	mux.HandleFunc("PATCH /api/tasks/{id}", h.move)
	return mux
}

// taskJSON is the wire format. It is separate from the entity so that the API
// and the domain can change independently.
type taskJSON struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// NextStatuses lets clients offer valid moves without copying the workflow.
	NextStatuses []task.Status `json:"nextStatuses"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
}

func toJSON(t task.Task) taskJSON {
	return taskJSON{
		ID: t.ID, Title: t.Title, Status: string(t.Status), NextStatuses: t.NextStatuses(),
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func (h *handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.ping(r.Context()); err != nil {
		h.log.ErrorContext(r.Context(), "health check failed", "error", err)
		h.writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	h.write(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	found, err := h.tasks.List(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]taskJSON, 0, len(found))
	for _, t := range found {
		out = append(out, toJSON(t))
	}
	h.write(w, http.StatusOK, out)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	t, err := h.tasks.Create(r.Context(), body.Title)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.write(w, http.StatusCreated, toJSON(t))
}

func (h *handler) move(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	t, err := h.tasks.Move(r.Context(), r.PathValue("id"), body.Status)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.write(w, http.StatusOK, toJSON(t))
}

func (h *handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.writeError(w, http.StatusBadRequest, "request body is not valid JSON for this endpoint")
		return false
	}
	return true
}

// fail maps domain errors to status codes. Anything unrecognized is logged and
// hidden from the client.
func (h *handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var transition *task.TransitionError
	switch {
	case errors.Is(err, task.ErrNotFound):
		h.writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, task.ErrInvalidTitle), errors.Is(err, task.ErrInvalidStatus):
		h.writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.As(err, &transition):
		h.writeError(w, http.StatusConflict, err.Error())
	default:
		h.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		h.writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *handler) writeError(w http.ResponseWriter, status int, message string) {
	h.write(w, status, map[string]string{"error": message})
}

func (h *handler) write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.log.Error("write response", "error", err)
	}
}
