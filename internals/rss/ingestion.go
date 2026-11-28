package rss

import (
	"context"
	"encoding/json"
)

func (s *Service) Ingest(
	ctx context.Context,
	source Source,
) error {

	// 1. Fetch RSS feed.
	result, err := s.fetcher.Fetch(ctx, source)
	if err != nil {
		return err
	}

	// 2. Skip unchanged feeds.
	if result.NotModified {
		return s.repository.UpdateFetchMetadata(
			ctx,
			source.ID,
			result.ETag,
			result.LastModified,
		)
	}

	// 3. Process new articles.
	for _, article := range result.Articles {

		// Insert only if the article doesn't exist.
		inserted, err := s.repository.SaveArticleIfNew(
			ctx,
			article,
		)
		if err != nil {
			return err
		}

		if !inserted {
			continue
		}

		// 4. Publish new articles to event processing.
		payload, err := json.Marshal(article)
		if err != nil {
			return err
		}

		err = s.publisher.Publish(
			ctx,
			"rss.article.created",
			payload,
		)
		if err != nil {
			return err
		}
	}

	// 5. Save ETag and Last-Modified for next fetch.
	return s.repository.UpdateFetchMetadata(
		ctx,
		source.ID,
		result.ETag,
		result.LastModified,
	)
}
