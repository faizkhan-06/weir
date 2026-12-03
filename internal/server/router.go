package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/faizkhan-06/weir/internal/httpx"
	appmw "github.com/faizkhan-06/weir/internal/middleware"
	"github.com/faizkhan-06/weir/internal/users"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Handlers struct {
	Users *users.Handler
	Auth  func(http.Handler) http.Handler
}

func NewRouter(log *slog.Logger, h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(appmw.RequestIDHeader)
	r.Use(chimw.ClientIPFromRemoteAddr)
	r.Use(appmw.Recover) // replaces chimw.Recoverer
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(appmw.Logger(log))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.NotFound("route not found"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, &httpx.AppError{
			Status: http.StatusMethodNotAllowed, Code: "method_not_allowed", Message: "method not allowed",
		})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			httpx.OK(w, r, map[string]string{"status": "ok"})
		})

		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", h.Users.Login)
			r.Post("/refresh", h.Users.Refresh)
			r.Post("/logout", h.Users.Logout)
		})

		r.Group(func(r chi.Router) {
			r.Use(h.Auth)
			r.Get("/me", h.Users.Me)
		})
	})

	return r
}
