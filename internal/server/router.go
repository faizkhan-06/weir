package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	appmw "github.com/faizkhan-06/weir/internal/middleware"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Handlers struct {
}

func NewRouter(log *slog.Logger, handlers Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.ClientIPFromRemoteAddr)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	r.Use(appmw.Logger(log))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write(fmt.Appendf([]byte{}, "Hello world"))
		})
	})

	return r

}
