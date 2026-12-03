package config

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	Env  string
	DB   DB
	HTTP HTTP
	Auth Auth
}

type DB struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type HTTP struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type Auth struct {
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Load() (*Config, error) {

	l := loader{}

	cfg := &Config{
		Env: l.str("APP_ENV", "development"),
		DB: DB{
			URL:             l.required("DATABASE_URL"),
			MaxOpenConns:    l.integer("DB_MAX_OPEN_CONNS", 20),
			MaxIdleConns:    l.integer("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: l.duration("DB_CONN_MAX_LIFETIME", time.Hour),
		},
		HTTP: HTTP{
			Port:            l.str("HTTP_PORT", "8080"),
			ReadTimeout:     l.duration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout:    l.duration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:     l.duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: l.duration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
		},
		Auth: Auth{
			JWTSecret:  l.required("JWT_SECRET"),
			AccessTTL:  l.duration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL: l.duration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		},
	}

	if cfg.DB.MaxIdleConns > cfg.DB.MaxOpenConns {
		l.errs = append(l.errs, errors.New("DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS"))
	}

	if err := errors.Join(l.errs...); err != nil {
		return nil, fmt.Errorf("invalid configuration:\n%w", err)
	}

	return cfg, nil
}
