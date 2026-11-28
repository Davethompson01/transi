package rss

import (
	"context"
	"time"
)

type Repository interface {
    ListDueSources(
        ctx context.Context,
        now time.Time,
        limit int,
    ) ([]Source, error)

    SaveArticleIfNew(
        ctx context.Context,
        article Article,
    ) (bool, error)

    UpdateFetchMetadata(
        ctx context.Context,
        sourceID string,
        etag string,
        lastModified string,
    ) error
}

type Publisher interface {
	Publish(
		ctx context.Context,
		routingKey string,
		message []byte,
	) error
}


