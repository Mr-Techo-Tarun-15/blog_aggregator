-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title TEXT,
    url TEXT,
    description TEXT,
    published_at TIMESTAMP NOT NULL,
    feed_id UUID,
    CONSTRAINT fk_feed 
        FOREIGN KEY(feed_id) 
        REFERENCES feeds(id)
        ON DELETE CASCADE,
    UNIQUE(url)
);

-- +goose Down