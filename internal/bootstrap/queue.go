package bootstrap

import (
	"context"
	"errors"
)

type queueResource struct{}

func prepareQueue(ctx context.Context, config QueueConfig) (*queueResource, error) {
	if !config.Enabled {
		return nil, nil
	}

	if config.Region == "" {
		return nil, errors.New("queue bootstrap is enabled but AWS_REGION is empty")
	}

	if config.URL == "" {
		return nil, errors.New("queue bootstrap is enabled but QUEUE_URL is empty")
	}

	return nil, notImplemented("queue")
}

func (queue *queueResource) Shutdown(ctx context.Context) error {
	return nil
}
