package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/faizkhan-06/weir/internal/config"
	appmw "github.com/faizkhan-06/weir/internal/middleware"
	"github.com/faizkhan-06/weir/internal/platform/auth"
	"github.com/faizkhan-06/weir/internal/server"
	"github.com/faizkhan-06/weir/internal/users"
	"github.com/uptrace/bun"
)

const (
	defaultEmail    = "admin@test.com"
	defaultPassword = "admin@123"
)

type App struct {
	Router http.Handler
}

func New(ctx context.Context, cfg *config.Config, db *bun.DB, log *slog.Logger) (*App, error) {
	hasher := auth.NewHasher(auth.DefaultParams, 4)

	jwtSvc, err := auth.NewJWT(cfg.Auth.JWTSecret, cfg.Auth.AccessTTL)
	if err != nil {
		return nil, fmt.Errorf("jwt: %w", err)
	}

	userRepo := users.NewRepository(db)
	userSvc := users.NewService(userRepo, hasher, jwtSvc, cfg.Auth.RefreshTTL)
	userHandler := users.NewHandler(userSvc)

	created, err := userSvc.SeedDefaultUser(ctx, defaultEmail, defaultPassword)
	if err != nil {
		return nil, fmt.Errorf("seed default user: %w", err)
	}
	if created {
		log.Warn("default user created, change the password after first login", "email", defaultEmail)
	}

	handlers := server.Handlers{
		Users: userHandler,
		Auth:  appmw.Auth(jwtSvc),
	}

	return &App{
		Router: server.NewRouter(log, handlers),
	}, nil
}
