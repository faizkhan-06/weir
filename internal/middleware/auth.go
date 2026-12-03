package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/faizkhan-06/weir/internal/httpx"
	"github.com/faizkhan-06/weir/internal/platform/auth"
)

type userIDKey struct{}

func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok
}

func Auth(j *auth.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || token == "" {
				httpx.WriteError(w, r, httpx.Unauthorized("missing bearer token"))
				return
			}
			id, err := j.Parse(token)
			if err != nil {
				httpx.WriteError(w, r, httpx.Unauthorized("invalid or expired token"))
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey{}, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
