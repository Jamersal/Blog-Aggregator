-- +goose Up

CREATE TABLE posts (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title TEXT,
    url TEXT UNIQUE,
    description TEXT NULL,
    published_at TIMESTAMP NULL,
    feed_id UUID NOT NULL,

    FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE

);
-- +goose Down
DROP TABLE
posts;