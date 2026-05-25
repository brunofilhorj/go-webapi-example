package bootstrap

import (
	"context"
	"errors"
)

type databaseResource struct{}

func prepareDatabase(ctx context.Context, config DatabaseConfig) (*databaseResource, error) {
	if !config.Enabled {
		return nil, nil
	}

	if config.URL == "" {
		return nil, errors.New("database bootstrap is enabled but DATABASE_URL is empty")
	}

	return nil, notImplemented("database")
}

func (database *databaseResource) Shutdown(ctx context.Context) error {
	return nil
}
