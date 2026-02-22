-- +goose Up

CREATE TABLE IF NOT EXISTS person (
   id uuid PRIMARY KEY,
   password_hash TEXT NOT NULL,
   created_at TIMESTAMP NOT NULL DEFAULT now()
);


-- +goose Down
DROP TABLE IF EXISTS person;