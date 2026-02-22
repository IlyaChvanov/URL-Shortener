package domain

import (
	"context"
	"fmt"
)

type URLRepo interface {
	SaveURL(ctx context.Context, originalURL string, alias string) error
}
type URLService struct {
	urlRepo URLRepo
}

func NewURLService(urlRepo URLRepo) *URLService {
	return &URLService{urlRepo: urlRepo}
}

func (u *URLService) SaveURL(ctx context.Context, originalURL string, alias string) error {
	if alias == "" {
		generatedAlias, err := u.generateAlias(originalURL)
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

func (u *URLService) generateAlias(originalURL string) (string, error) {
	//todo generate
}
