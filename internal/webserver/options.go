package webserver

import (
	"net/http"
	"time"
)

// Option customizes a WebServer during construction.
type Option func(*config)

// Timeouts groups the HTTP server and graceful shutdown timeout settings.
type Timeouts struct {
	Shutdown   time.Duration
	ReadHeader time.Duration
	Read       time.Duration
	Write      time.Duration
	Idle       time.Duration
}

type config struct {
	addr              string
	handler           http.Handler
	middlewares       []Middleware
	shutdownTimeout   time.Duration
	readHeaderTimeout time.Duration
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
}

func defaultConfig(handler http.Handler) config {
	if handler == nil {
		handler = http.NewServeMux()
	}

	return config{
		addr:            ":8080",
		handler:         handler,
		shutdownTimeout: 5 * time.Second,
	}
}

// WithAddr sets the TCP address used by the server.
//
// Example:
//
//	webserver.WithAddr(":8080")
func WithAddr(addr string) Option {
	return func(config *config) {
		if addr != "" {
			config.addr = addr
		}
	}
}

// WithMiddlewares applies middlewares around the root handler.
//
// Middlewares are executed in the same order they are provided.
func WithMiddlewares(middlewares ...Middleware) Option {
	return func(config *config) {
		config.middlewares = middlewares
	}
}

// WithShutdownTimeout sets how long Run and RunContext wait for graceful shutdown.
func WithShutdownTimeout(timeout time.Duration) Option {
	return func(config *config) {
		if timeout > 0 {
			config.shutdownTimeout = timeout
		}
	}
}

// WithReadHeaderTimeout sets the maximum time to read request headers.
func WithReadHeaderTimeout(timeout time.Duration) Option {
	return func(config *config) {
		config.readHeaderTimeout = timeout
	}
}

// WithReadTimeout sets the maximum time to read the entire request.
func WithReadTimeout(timeout time.Duration) Option {
	return func(config *config) {
		config.readTimeout = timeout
	}
}

// WithWriteTimeout sets the maximum time before timing out response writes.
func WithWriteTimeout(timeout time.Duration) Option {
	return func(config *config) {
		config.writeTimeout = timeout
	}
}

// WithIdleTimeout sets how long idle keep-alive connections stay open.
func WithIdleTimeout(timeout time.Duration) Option {
	return func(config *config) {
		config.idleTimeout = timeout
	}
}

// WithTimeouts sets all timeout options at once.
func WithTimeouts(timeouts Timeouts) Option {
	return func(config *config) {
		if timeouts.Shutdown > 0 {
			config.shutdownTimeout = timeouts.Shutdown
		}

		config.readHeaderTimeout = timeouts.ReadHeader
		config.readTimeout = timeouts.Read
		config.writeTimeout = timeouts.Write
		config.idleTimeout = timeouts.Idle
	}
}
