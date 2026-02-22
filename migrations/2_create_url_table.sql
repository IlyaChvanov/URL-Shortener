-- +goose Up

CREATE TABLE IF NOT EXISTS url(
  id UUID PRIMARY KEY,
  alias TEXT NOT NULL UNIQUE,
  url TEXT NOT NULL,
  visit int
);

CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);

-- +goose Down
DROP TABLE IF EXISTS url;