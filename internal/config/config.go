package config

import (
	"errors"
	"fmt"
	"time"
)

type Config struct {
	Env string
	DB  DB
}

type DB struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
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
	}

	if cfg.DB.MaxIdleConns > cfg.DB.MaxOpenConns {
		l.errs = append(l.errs, errors.New("DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS"))
	}

	if err := errors.Join(l.errs...); err != nil {
		return nil, fmt.Errorf("invalid configuration:\n%w", err)
	}

	return cfg, nil
}
