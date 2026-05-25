package webserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// Middleware wraps an http.Handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// WebServer wraps http.Server with sensible defaults and graceful shutdown.
type WebServer struct {
	httpServer      *http.Server
	shutdownTimeout time.Duration
}

// New creates a WebServer using the provided root handler and optional settings.
//
// Example:
//
//	appServer := webserver.New(
//		mux,
//		webserver.WithAddr(":8080"),
//		webserver.WithMiddlewares(recovery, logging),
//	)
func New(handler http.Handler, options ...Option) *WebServer {
	config := defaultConfig(handler)

	for _, option := range options {
		if option != nil {
			option(&config)
		}
	}

	warnMissingRecovery(config.middlewares)

	return &WebServer{
		httpServer: &http.Server{
			Addr:              config.addr,
			Handler:           chain(config.handler, config.middlewares...),
			ReadHeaderTimeout: config.readHeaderTimeout,
			ReadTimeout:       config.readTimeout,
			WriteTimeout:      config.writeTimeout,
			IdleTimeout:       config.idleTimeout,
		},
		shutdownTimeout: config.shutdownTimeout,
	}
}

// Addr returns the address configured for the underlying HTTP server.
func (s *WebServer) Addr() string {
	return s.httpServer.Addr
}

// Run starts the server and listens for SIGINT or SIGTERM to shut it down.
func (s *WebServer) Run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	return s.RunContext(ctx)
}

// RunContext starts the server and shuts it down when the context is canceled.
func (s *WebServer) RunContext(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		err := s.httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}

		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()

		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}

		return nil
	}
}

func chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}

	return handler
}

func warnMissingRecovery(middlewares []Middleware) {
	if len(middlewares) == 0 || isRecoveryMiddleware(middlewares[0]) {
		return
	}

	slog.Warn("recovery middleware should be configured as the first global middleware")
}

func isRecoveryMiddleware(middleware Middleware) bool {
	if middleware == nil {
		return false
	}

	name := runtime.FuncForPC(reflect.ValueOf(middleware).Pointer()).Name()

	return strings.HasSuffix(name, ".Recovery")
}
