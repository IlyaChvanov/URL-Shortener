package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type URLRepo struct {
	db *sql.DB
}

func NewURLRepo(db *sql.DB) *URLRepo {
	return &URLRepo{db: db}
}

func (u *URLRepo) SaveURL(ctx context.Context, originalURL string, alias string) error {
	query := "INSERT INTO url (id, url, alias) VALUES ($1, $2, $3)"
	_, err := u.db.ExecContext(ctx, query, uuid.New(), originalURL, alias)
	return err
}
