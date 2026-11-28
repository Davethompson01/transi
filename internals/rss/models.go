package rss

import "time"

type Source struct {
    ID           string
    Name         string
    URL          string
    ETag         string
    LastModified string
}

type Article struct {
    SourceID    string
    SourceName  string
    ExternalID  string
    Title       string
    Link        string
    Description string
    Content     string
    Author      string
    PublishedAt *time.Time
    FetchedAt   time.Time
}

type FetchResult struct {
    Articles     []Article
    ETag         string
    LastModified string
    NotModified  bool
}