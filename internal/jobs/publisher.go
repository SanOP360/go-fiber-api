package jobs

import "context"

type Publisher interface {
    PublishProcess(ctx context.Context, imageID string, operations map[string]any) error
}

type NoopPublisher struct{}

func (NoopPublisher) PublishProcess(ctx context.Context, imageID string, operations map[string]any) error {
    return nil
}


