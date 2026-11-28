package repositary

import (
	"context"
	"database/sql"
	"time"
	"transi/internals/rss"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewRSSRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) UpdateFetchMetadata(
	ctx context.Context,
	sourceID string,
	etag string,
	lastModified string,
) error {

	query := `
        UPDATE rss_sources
        SET etag = $1,
            last_modified = $2,
            last_fetched_at = $3
        WHERE id = $4
    `

	_, err := r.db.ExecContext(
		ctx,
		query,
		etag,
		lastModified,
		time.Now(),
		sourceID,
	)

	return err
}

func (r *PostgresRepository) ListDueSources(
	ctx context.Context,
	now time.Time,
	limit int,
) ([]rss.Source, error) {

	query := `
        SELECT id, url, etag, last_modified
        FROM rss_sources
        WHERE next_fetch_at <= $1
        ORDER BY next_fetch_at ASC
        LIMIT $2
    `

	rows, err := r.db.QueryContext(ctx, query, now, limit)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var sources []rss.Source

	for rows.Next() {
		var source rss.Source

		err := rows.Scan(
			&source.ID,
			&source.URL,
			&source.ETag,
			&source.LastModified,
		)

		if err != nil {
			return nil, err
		}

		sources = append(sources, source)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sources, nil
}
