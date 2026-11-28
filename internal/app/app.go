package app

import (
	"log/slog"
	"net/http"

	"github.com/faizkhan-06/weir/internal/config"
	"github.com/faizkhan-06/weir/internal/server"
	"github.com/uptrace/bun"
)

type App struct {
	Router http.Handler
}

func New(cfg *config.Config, db *bun.DB, log *slog.Logger) *App {
	handler := server.Handlers{}

	return &App{
		Router: server.NewRouter(log, handler),
	}
}
