package bootstrap

import (
	"github.com/brunofilhorj/go-webapi-example/internal/middlewares"
	"github.com/brunofilhorj/go-webapi-example/internal/routes"
	"github.com/brunofilhorj/go-webapi-example/internal/webserver"
)

// NewWebServer wires the application routes, middlewares, and server options.
func NewWebServer(config Config, routeProviders ...routes.RouteProvider) *webserver.WebServer {
	options := []webserver.Option{
		webserver.WithRoutes(routes.FromProviders(routeProviders...)...),
		webserver.WithMiddlewares(
			middlewares.Recovery,
			middlewares.Logging,
		),
	}

	if config.HTTPAddr != "" {
		options = append(options, webserver.WithAddr(config.HTTPAddr))
	}

	return webserver.New(
		nil,
		options...,
	)
}

// NewDefaultWebServer wires the default API server.
func NewDefaultWebServer() *webserver.WebServer {
	return NewWebServer(Config{}, routes.DefaultRouteProviders()...)
}
