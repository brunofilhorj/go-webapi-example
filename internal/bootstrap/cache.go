package bootstrap

import (
	"context"
	"errors"
)

type cacheResource struct{}

func prepareCache(ctx context.Context, config CacheConfig) (*cacheResource, error) {
	if !config.Enabled {
		return nil, nil
	}

	if config.Addr == "" {
		return nil, errors.New("cache bootstrap is enabled but CACHE_ADDR is empty")
	}

	return nil, notImplemented("cache")
}

func (cache *cacheResource) Shutdown(ctx context.Context) error {
	return nil
}
