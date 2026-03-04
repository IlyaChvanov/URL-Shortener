package domain

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

type URLRepo interface {
	SaveURL(ctx context.Context, originalURL string, alias string) error
	IsAliasExist(ctx context.Context, alias string) (bool, error)
	GetOriginalURL(ctx context.Context, alias string) (string, error)
}
type URLService struct {
	urlRepo URLRepo
}

func NewURLService(urlRepo URLRepo) *URLService {
	return &URLService{urlRepo: urlRepo}
}

func (u *URLService) SaveURL(ctx context.Context, originalURL string, alias string) error {
	if alias == "" {
		generatedAlias, err := u.generateAlias(ctx, originalURL)
		if err != nil {
			return fmt.Errorf("cannot generate alias: %w", err)
		}
		alias = generatedAlias
	}

	if err := u.urlRepo.SaveURL(ctx, originalURL, alias); err != nil {
		return fmt.Errorf("cannot save url: %w", err)
	}

	return nil
}

func (u *URLService) generateAlias(ctx context.Context, originalURL string) (string, error) {
	hash := sha256.Sum256([]byte(originalURL))

	const maxAttempts = 10

	for i := 0; i < maxAttempts; i++ {
		alias := base64.RawURLEncoding.EncodeToString(hash[:6])

		exists, err := u.urlRepo.IsAliasExist(ctx, alias)
		if err != nil {
			return "", err
		}

		if !exists {
			return alias, nil
		}

		hash = sha256.Sum256(hash[:])

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
	}

	return "", fmt.Errorf("cannot generate unique alias from: %w", originalURL)
}

func (u *URLService) Redirect(ctx context.Context, alias string) (string, error) {
	if alias == "" {
		return "", fmt.Errorf("alias is empty")
	}

	originalURL, err := u.urlRepo.GetOriginalURL(ctx, alias)
	if err != nil {
		return "", err
	}

	if originalURL == "" {
		return "", fmt.Errorf("url not found")
	}

	return originalURL, nil
}
