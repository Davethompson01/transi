package rss

import (
    "bytes"
    "context"
    "fmt"
    "io"
    "net/http"
    "time"

    "github.com/mmcdole/gofeed"
)

const maxFeedBytes = 5 << 20 // 5 MB

type Fetcher struct {
    client *http.Client
}

func NewFetcher() *Fetcher {
    return &Fetcher{
        client: &http.Client{
            Timeout: 15 * time.Second,
        },
    }
}

func (f *Fetcher) Fetch(
    ctx context.Context,
    source Source,
) (*FetchResult, error) {

    req, err := http.NewRequestWithContext(
        ctx,
        http.MethodGet,
        source.URL,
        nil,
    )
    if err != nil {
        return nil, err
    }

    req.Header.Set("User-Agent", "SIGNAL-RSS-Ingestion/1.0")
    req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml")

    // Avoid downloading unchanged feeds repeatedly.
    if source.ETag != "" {
        req.Header.Set("If-None-Match", source.ETag)
    }

    if source.LastModified != "" {
        req.Header.Set("If-Modified-Since", source.LastModified)
    }

    resp, err := f.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    result := &FetchResult{
        ETag:         resp.Header.Get("ETag"),
        LastModified: resp.Header.Get("Last-Modified"),
    }

    // The feed has not changed.
    if resp.StatusCode == http.StatusNotModified {
        result.NotModified = true
        return result, nil
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(
            "RSS request failed: HTTP %d",
            resp.StatusCode,
        )
    }

    // Limit how much data we accept from a feed.
    body, err := io.ReadAll(
        io.LimitReader(resp.Body, maxFeedBytes+1),
    )
    if err != nil {
        return nil, err
    }

    if len(body) > maxFeedBytes {
        return nil, fmt.Errorf("RSS feed exceeds maximum size")
    }

    // Parse RSS, Atom or JSON Feed.
    parser := gofeed.NewParser()

    feed, err := parser.Parse(bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("RSS parsing failed: %w", err)
    }

    for _, item := range feed.Items {
        article := NormalizeArticle(source, item)

        result.Articles = append(
            result.Articles,
            article,
        )
    }

    return result, nil
}