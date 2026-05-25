package handlers

import (
	"log/slog"
	"net/http"
	"time"
)

func Hello(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	select {
	case <-time.After(5 * time.Second):
		_, _ = w.Write([]byte("processed\n"))

	case <-ctx.Done():
		slog.Info("request canceled", "path", r.URL.Path)
	}
}
