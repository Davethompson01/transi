-- contains signal monitors

CREATE TABLE rss_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name TEXT NOT NULL,
    feed_url TEXT NOT NULL UNIQUE,

    enabled BOOLEAN DEFAULT TRUE,

    poll_interval_seconds INTEGER DEFAULT 300,

    etag TEXT,
    last_modified TEXT,

    last_fetched_at TIMESTAMPTZ,
    next_fetch_at TIMESTAMPTZ DEFAULT NOW(),

    last_error TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW()
);




-- contains the article collect our signal

CREATE TABLE rss_articles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    source_id UUID NOT NULL REFERENCES rss_sources(id),

    external_id TEXT NOT NULL,

    title TEXT NOT NULL,
    link TEXT,

    description TEXT,
    content TEXT,

    author TEXT,

    published_at TIMESTAMPTZ,
    fetched_at TIMESTAMPTZ DEFAULT NOW(),

    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(source_id, external_id)
);