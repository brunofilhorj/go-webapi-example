package routes

import "github.com/brunofilhorj/go-webapi-example/internal/webserver"

// RouteProvider provides the routes owned by a handler group.
type RouteProvider interface {
	Routes() []webserver.Route
}

// DefaultRouteProviders returns the route groups enabled for the API.
func DefaultRouteProviders() []RouteProvider {
	return []RouteProvider{
		Hello{},
		Users{},
	}
}

// FromProviders collects routes from the provided route groups.
func FromProviders(providers ...RouteProvider) []webserver.Route {
	routes := make([]webserver.Route, 0)

	for _, provider := range providers {
		if provider == nil {
			continue
		}

		routes = append(routes, provider.Routes()...)
	}

	return routes
}
