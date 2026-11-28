package rss

import (
	"context"
)

type rabbitMQPublisher interface {
	Publish(ctx context.Context, routingKey string, message []byte) error
}
