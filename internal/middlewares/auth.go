package middlewares

import (
	"log/slog"
	"net/http"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request received", "middleware", "auth", "method", r.Method, "path", r.URL.Path)

		next.ServeHTTP(w, r)

		slog.Info("response sent", "middleware", "auth", "method", r.Method, "path", r.URL.Path)
	})
}
