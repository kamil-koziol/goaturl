package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/kamil-koziol/goaturl/internal/model"
	"github.com/kamil-koziol/goaturl/internal/store"
)

const MAX_LINK_LEN = 8
const URLCounterName = "urlcounter"

type URLService interface {
	Create(ctx context.Context, url *model.URL) error
	Get(ctx context.Context, source string) (*model.URL, error)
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

func genererateSequence(k int) string {
	availableChars := "qwertyuiopasdfghjklzxcvbnm"
	availableChars += strings.ToUpper(availableChars)

	result := ""
	base := len(availableChars)
	for {
		rem := k % base
		result += string(availableChars[rem])
		k /= base
		if k == 0 {
			break
		}
	}

	pad := ""
	for range MAX_LINK_LEN - len(result) {
		pad += string(availableChars[0])
	}
	return pad + result
}

func (s *DefaultUrlService) GenerateShortenedLink(ctx context.Context) (string, error) {
	count, err := s.Storage.Counter.GetAndInc(ctx, URLCounterName)
	if err != nil {
		return "", err
	}

	return genererateSequence(count.Count), nil
}

func (s *DefaultUrlService) Get(ctx context.Context, source string) (*model.URL, error) {
	url, err := s.Storage.URL.Get(ctx, source)
	return url, err
}
