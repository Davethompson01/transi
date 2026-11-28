package rss

import (
	"context"
)

type rssRepository interface {
	Save(ctx context.Context, article Article) error
}

// func (r *repo) UpdateFetchMetadata(
// 	ctx context.Context,
// 	sourceID string,
// 	etag string,
// 	lastModified string,
// ) error {

// 	query := `
//         UPDATE rss_sources
//         SET etag = $1,
//             last_modified = $2,
//             last_fetched_at = NOW()
//         WHERE id = $3
//     `

// 	_, err := r.db.ExecContext(
// 		ctx,
// 		query,
// 		etag,
// 		lastModified,
// 		sourceID,
// 	)

// 	return err
// }
