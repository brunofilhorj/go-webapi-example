package webserver

import "net/http"

// Route describes a single HTTP route registered on a ServeMux.
type Route struct {
	pattern     string
	handler     http.Handler
	middlewares []Middleware
}

// Handle creates a route with optional middlewares applied only to this route.
func Handle(pattern string, handler http.Handler, middlewares ...Middleware) Route {
	return Route{
		pattern:     pattern,
		handler:     handler,
		middlewares: middlewares,
	}
}

// HandleFunc creates a route from a handler function with optional route middlewares.
func HandleFunc(pattern string, handlerFunc http.HandlerFunc, middlewares ...Middleware) Route {
	return Handle(pattern, handlerFunc, middlewares...)
}

// WithRoutes registers routes on a new ServeMux and uses it as the root handler.
func WithRoutes(routes ...Route) Option {
	return func(config *config) {
		mux := http.NewServeMux()

		for _, route := range routes {
			if route.handler == nil {
				continue
			}

			mux.Handle(route.pattern, chain(route.handler, route.middlewares...))
		}

		config.handler = mux
	}
}
