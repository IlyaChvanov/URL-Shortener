package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type URLRepo struct {
	db *sql.DB
}

func (u *URLRepo) GetOriginalURL(ctx context.Context, alias string) (string, error) {
	query := `
		SELECT original_url
		FROM url
		WHERE alias = $1
	`

	var originalURL string

	err := u.db.QueryRowContext(ctx, query, alias).Scan(&originalURL)
	if err != nil {
		return "", err
	}

	return originalURL, nil
}

func NewURLRepo(db *sql.DB) *URLRepo {
	return &URLRepo{db: db}
}

func (u *URLRepo) SaveURL(ctx context.Context, originalURL string, alias string) error {
	query := "INSERT INTO url (id, url, alias) VALUES ($1, $2, $3)"
	_, err := u.db.ExecContext(ctx, query, uuid.New(), originalURL, alias)
	return err
}

func (u *URLRepo) IsAliasExist(ctx context.Context, alias string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM url
			WHERE alias = $1
		)
	`

	var exists bool

	err := u.db.QueryRowContext(ctx, query, alias).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
