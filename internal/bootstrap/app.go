package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/brunofilhorj/go-webapi-example/internal/routes"
	"github.com/brunofilhorj/go-webapi-example/internal/webserver"
)

// App groups the resources required to run the application.
type App struct {
	Server *webserver.WebServer

	resources []resource
}

type resource interface {
	Shutdown(context.Context) error
}

// NewApp prepares application resources and wires the web server.
func NewApp(ctx context.Context, config Config) (*App, error) {
	resources, err := prepareResources(ctx, config)
	if err != nil {
		return nil, err
	}

	return &App{
		Server:    NewWebServer(config, routes.DefaultRouteProviders()...),
		resources: resources,
	}, nil
}

// Run starts the HTTP server and waits for its shutdown signal.
func (app *App) Run() error {
	return app.Server.Run()
}

// RunContext starts the HTTP server and stops when the context is canceled.
func (app *App) RunContext(ctx context.Context) error {
	return app.Server.RunContext(ctx)
}

// Shutdown closes resources initialized during bootstrap.
func (app *App) Shutdown(ctx context.Context) error {
	var errs []error

	for i := len(app.resources) - 1; i >= 0; i-- {
		if err := app.resources[i].Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func prepareResources(ctx context.Context, config Config) ([]resource, error) {
	var resources []resource

	database, err := prepareDatabase(ctx, config.Database)
	if err != nil {
		return nil, err
	}

	if database != nil {
		resources = append(resources, database)
	}

	cache, err := prepareCache(ctx, config.Cache)
	if err != nil {
		return nil, err
	}

	if cache != nil {
		resources = append(resources, cache)
	}

	queue, err := prepareQueue(ctx, config.Queue)
	if err != nil {
		return nil, err
	}

	if queue != nil {
		resources = append(resources, queue)
	}

	return resources, nil
}

func notImplemented(resource string) error {
	return fmt.Errorf("%s bootstrap is enabled but not implemented yet", resource)
}
