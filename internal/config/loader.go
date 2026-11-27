package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type loader struct{ errs []error }

func (l *loader) str(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (l *loader) integer(key string, def int) int {
	return parse(l, key, def, strconv.Atoi, "an integer")
}

func (l *loader) bool(key string, def bool) bool {
	return parse(l, key, def, strconv.ParseBool, "true/false")
}

func (l *loader) duration(key string, def time.Duration) time.Duration {
	return parse(l, key, def, time.ParseDuration, "a duration like 5s or 15m")
}

func (l *loader) required(key string) string {
	v := os.Getenv(key)
	if v == "" {
		l.errs = append(l.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

func parse[T any](l *loader, key string, def T, conv func(string) (T, error), want string) T {
	v := os.Getenv(key)

	if v == "" {
		return def
	}

	out, err := conv(key)

	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s must be %s, got %q", key, want, v))
		return def
	}

	return out
}
