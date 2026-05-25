package webserver

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewUsesDefaultConfig(t *testing.T) {
	server := New(nil)

	if server.Addr() != ":8080" {
		t.Fatalf("expected default addr %q, got %q", ":8080", server.Addr())
	}

	if server.shutdownTimeout != 5*time.Second {
		t.Fatalf("expected default shutdown timeout %s, got %s", 5*time.Second, server.shutdownTimeout)
	}

	if server.httpServer.Handler == nil {
		t.Fatal("expected default handler to be configured")
	}
}

func TestNewAppliesOptions(t *testing.T) {
	timeouts := Timeouts{
		Shutdown:   2 * time.Second,
		ReadHeader: 3 * time.Second,
		Read:       4 * time.Second,
		Write:      5 * time.Second,
		Idle:       6 * time.Second,
	}

	server := New(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
		WithAddr(":9090"),
		WithTimeouts(timeouts),
	)

	if server.Addr() != ":9090" {
		t.Fatalf("expected addr %q, got %q", ":9090", server.Addr())
	}

	if server.shutdownTimeout != timeouts.Shutdown {
		t.Fatalf("expected shutdown timeout %s, got %s", timeouts.Shutdown, server.shutdownTimeout)
	}

	if server.httpServer.ReadHeaderTimeout != timeouts.ReadHeader {
		t.Fatalf("expected read header timeout %s, got %s", timeouts.ReadHeader, server.httpServer.ReadHeaderTimeout)
	}

	if server.httpServer.ReadTimeout != timeouts.Read {
		t.Fatalf("expected read timeout %s, got %s", timeouts.Read, server.httpServer.ReadTimeout)
	}

	if server.httpServer.WriteTimeout != timeouts.Write {
		t.Fatalf("expected write timeout %s, got %s", timeouts.Write, server.httpServer.WriteTimeout)
	}

	if server.httpServer.IdleTimeout != timeouts.Idle {
		t.Fatalf("expected idle timeout %s, got %s", timeouts.Idle, server.httpServer.IdleTimeout)
	}
}

func TestNewAppliesGlobalMiddlewaresInOrder(t *testing.T) {
	var calls []string

	server := New(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls = append(calls, "handler")
			w.WriteHeader(http.StatusNoContent)
		}),
		WithMiddlewares(
			Recovery,
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls = append(calls, "first before")
					next.ServeHTTP(w, r)
					calls = append(calls, "first after")
				})
			},
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls = append(calls, "second before")
					next.ServeHTTP(w, r)
					calls = append(calls, "second after")
				})
			},
		),
	)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	server.httpServer.Handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}

	expectedCalls := []string{
		"first before",
		"second before",
		"handler",
		"second after",
		"first after",
	}

	if len(calls) != len(expectedCalls) {
		t.Fatalf("expected calls %v, got %v", expectedCalls, calls)
	}

	for i := range expectedCalls {
		if calls[i] != expectedCalls[i] {
			t.Fatalf("expected calls %v, got %v", expectedCalls, calls)
		}
	}
}

func TestNewWarnsWhenRecoveryIsNotFirstGlobalMiddleware(t *testing.T) {
	var logs bytes.Buffer
	originalLogger := slog.Default()
	defer slog.SetDefault(originalLogger)

	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))

	New(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
		WithMiddlewares(func(next http.Handler) http.Handler {
			return next
		}),
	)

	if !strings.Contains(logs.String(), "level=WARN") {
		t.Fatalf("expected warn level, got %q", logs.String())
	}

	if !strings.Contains(logs.String(), "msg=\"recovery middleware should be configured as the first global middleware\"") {
		t.Fatalf("expected recovery warning, got %q", logs.String())
	}
}

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Recovery", "applied")
		next.ServeHTTP(w, r)
	})
}
