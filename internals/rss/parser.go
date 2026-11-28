package rss

import (
    "crypto/sha256"
    "encoding/hex"
    "strings"
    "time"

    "github.com/mmcdole/gofeed"
)

func NormalizeArticle(
    source Source,
    item *gofeed.Item,
) Article {

    // Generate an identifier for deduplication.
    externalID := strings.TrimSpace(item.GUID)

    if externalID == "" {
        externalID = strings.TrimSpace(item.Link)
    }

    // Some publishers provide neither GUID nor link.
    if externalID == "" {
        value := item.Title + item.Published + item.Description
        hash := sha256.Sum256([]byte(value))
        externalID = hex.EncodeToString(hash[:])
    }

    author := ""

    if item.Author != nil {
        author = item.Author.Name
    }

    publishedAt := item.PublishedParsed

    if publishedAt == nil {
        publishedAt = item.UpdatedParsed
    }

    return Article{
        SourceID:    source.ID,
        SourceName:  source.Name,
        ExternalID:  externalID,
        Title:       item.Title,
        Link:        item.Link,
        Description: item.Description,
        Content:     item.Content,
        Author:      author,
        PublishedAt: publishedAt,
        FetchedAt:   time.Now().UTC(),
    }
}