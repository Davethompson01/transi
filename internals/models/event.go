package event

import "time"

type Event struct {
	ID         string `json:"id"`
	Source     string `json:"source"`
	SourceID   string `json:"source_id"`
	SourceName string `json:"source_name"`

	Title   string `json:"title"`
	Content string `json:"content"`
	URL     string `json:"url"`

	EventType string   `json:"event_type"`
	Entities  []string `json:"entities"`

	PublishedAt time.Time `json:"published_at"`
	IngestedAt  time.Time `json:"ingested_at"`
}
