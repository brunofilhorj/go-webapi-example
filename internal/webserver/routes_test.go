package webserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithRoutesRegistersHandlers(t *testing.T) {
	server := New(
		nil,
		WithRoutes(
			HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusAccepted)
			}),
		),
	)

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	response := httptest.NewRecorder()

	server.httpServer.Handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestWithRoutesAppliesRouteMiddlewares(t *testing.T) {
	server := New(
		nil,
		WithRoutes(
			HandleFunc(
				"GET /hello",
				func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-Route-Middleware") != "applied" {
						t.Fatal("route middleware was not applied")
					}

					w.WriteHeader(http.StatusNoContent)
				},
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						r.Header.Set("X-Route-Middleware", "applied")
						next.ServeHTTP(w, r)
					})
				},
			),
		),
	)

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	response := httptest.NewRecorder()

	server.httpServer.Handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}
}
