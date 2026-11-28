package rss

import (
	"context"
	"log"
	"time"
)

// type Repository interface {
// 	ListDueSources(
// 		ctx context.Context,
// 		now time.Time,
// 		limit int,
// 	) ([]Source, error)

// 	SaveArticleIfNew(
// 		ctx context.Context,
// 		article Article,
// 	) (bool, error)

// 	UpdateFetchMetadata(
// 		ctx context.Context,
// 		sourceID string,
// 		etag string,
// 		lastModified string,
// 	) error
// }

// type Publisher interface {
// 	Publish(
// 		ctx context.Context,
// 		article Article,
// 	) error
// }

type Service struct {
	fetcher    *Fetcher
	repository Repository
	publisher  Publisher
}

func NewService(
	fetcher *Fetcher,
	repository Repository,
	publisher Publisher,
) *Service {
	return &Service{
		fetcher:    fetcher,
		repository: repository,
		publisher:  publisher,
	}
}



func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		// Fetch sources whose next_fetch_at is due.
		if err := s.PollDueSources(ctx); err != nil {
			log.Printf("RSS ingestion error: %v", err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			continue
		}
	}
}


func (s *Service) PollDueSources(ctx context.Context) error {
    sources, err := s.repository.ListDueSources(
        ctx,
        time.Now().UTC(),
        50,
    )
    if err != nil {
        return err
    }

    for _, source := range sources {
        if err := s.Ingest(ctx, source); err != nil {
            log.Printf(
                "Failed to ingest RSS source %s: %v",
                source.Name,
                err,
            )
        }
    }

    return nil
}
