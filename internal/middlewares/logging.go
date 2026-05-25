package middlewares

import (
	"log/slog"
	"net/http"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request received", "middleware", "logging", "method", r.Method, "path", r.URL.Path)

		next.ServeHTTP(w, r)

		slog.Info("response sent", "middleware", "logging", "method", r.Method, "path", r.URL.Path)
	})
}
