package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// ---------- request id (set by middleware) ----------

type ctxKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// ---------- envelope ----------

type Meta struct {
	RequestID  string `json:"request_id,omitempty"`
	Page       int    `json:"page,omitempty"`
	PerPage    int    `json:"per_page,omitempty"`
	Total      int64  `json:"total,omitempty"`
	TotalPages int    `json:"total_pages,omitempty"`
}

type successBody struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
	Meta    Meta `json:"meta"`
}

type errorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

type errorEnvelope struct {
	Success bool      `json:"success"`
	Error   errorBody `json:"error"`
	Meta    Meta      `json:"meta"`
}

type Pagination struct {
	Page    int
	PerPage int
	Total   int64
}

// ---------- low-level writer ----------

// write marshals first, so a marshal failure can still return a clean 500.
func write(w http.ResponseWriter, status int, v any) {
	buf, err := json.Marshal(v)
	if err != nil {
		slog.Error("failed to marshal response", "error", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"internal_error","message":"something went wrong"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(buf)
}

// ---------- success ----------

func respond(w http.ResponseWriter, r *http.Request, status int, data any, meta Meta) {
	meta.RequestID = RequestID(r.Context())
	write(w, status, successBody{Success: true, Data: data, Meta: meta})
}

func OK(w http.ResponseWriter, r *http.Request, data any) {
	respond(w, r, http.StatusOK, data, Meta{})
}

func Created(w http.ResponseWriter, r *http.Request, data any) {
	respond(w, r, http.StatusCreated, data, Meta{})
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func List(w http.ResponseWriter, r *http.Request, items any, p Pagination) {
	totalPages := 0
	if p.PerPage > 0 {
		totalPages = int((p.Total + int64(p.PerPage) - 1) / int64(p.PerPage))
	}
	respond(w, r, http.StatusOK, items, Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      p.Total,
		TotalPages: totalPages,
	})
}

// ---------- errors ----------

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var app *AppError
	if !errors.As(err, &app) {
		app = Internal(err)
	}

	reqID := RequestID(r.Context())

	if app.Status >= 500 {
		slog.Error("request failed",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
	}

	write(w, app.Status, errorEnvelope{
		Success: false,
		Error:   errorBody{Code: app.Code, Message: app.Message, Details: app.Details},
		Meta:    Meta{RequestID: reqID},
	})
}
