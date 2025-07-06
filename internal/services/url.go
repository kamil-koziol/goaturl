package services

import (
	"context"
	"fmt"

	"github.com/kamil-koziol/goaturl/internal/model"
	"github.com/kamil-koziol/goaturl/internal/store"
)

type URLService interface {
	Create(ctx context.Context, url *model.URL) error
	GenerateShortenedLink(ctx context.Context) (string, error)
}

type DefaultUrlService struct {
	Storage *store.Storage
}

func (s *DefaultUrlService) Create(ctx context.Context, url *model.URL) error {
	if url.Source == "" {
		shortened, err := s.GenerateShortenedLink(ctx)
		if err != nil {
			return fmt.Errorf("failed to create shortened link: %w", err)
		}
		url.Source = shortened
	}

	err := s.Storage.URL.Create(ctx, url)
	if err != nil {
		return fmt.Errorf("storage create failure: %w", err)
	}

	return nil
}

func (s *DefaultUrlService) GenerateShortenedLink(ctx context.Context) (string, error) {
	return "qwertyui", nil
}
