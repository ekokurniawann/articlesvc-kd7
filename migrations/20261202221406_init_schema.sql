
-- +goose Up

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE authors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE articles_kd7 (
    id TEXT PRIMARY KEY,
    author_id TEXT NOT NULL REFERENCES authors(id),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMP
);

CREATE INDEX idx_authors_name
ON authors (name);

CREATE INDEX idx_articles_kd7_author_id
ON articles_kd7 (author_id);

CREATE INDEX idx_articles_kd7_created_at_id
ON articles_kd7 (
    created_at DESC NULLS LAST,
    id DESC
);

CREATE INDEX idx_articles_kd7_title_trgm
ON articles_kd7
USING GIN (title gin_trgm_ops);


-- +goose Down

DROP TABLE articles_kd7;
DROP TABLE authors;

DROP EXTENSION IF EXISTS pg_trgm;
