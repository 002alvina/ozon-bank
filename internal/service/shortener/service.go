package shortener

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"alvina-test-ozon/internal/storage"
)

const maxGenerationAttempts = 1024

var (
	ErrInvalidURL                 = errors.New("Неправильный URL")
	ErrInvalidShortCode           = errors.New("Неправильный хеш")
	ErrGenerationAttemptsExceeded = errors.New("Невозможно сгенерировать хеш")
)

type Service struct {
	repository storage.Repository
	generator  *HashGenerator
}

func NewService(repository storage.Repository, generator *HashGenerator) *Service {
	return &Service{
		repository: repository,
		generator:  generator,
	}
}

func (s *Service) CreateShort(ctx context.Context, originalURL string) (string, error) {
	normalizedURL, err := normalizeURL(originalURL)
	if err != nil {
		return "", err
	}

	existingCode, err := s.repository.GetShortByOriginal(ctx, normalizedURL)
	if err == nil {
		return existingCode, nil
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return "", fmt.Errorf("Ошибка в поиске хеша: %w", err)
	}

	for attempt := 0; attempt < maxGenerationAttempts; attempt++ {
		candidate := s.generator.Generate(normalizedURL, attempt)

		err = s.repository.Create(ctx, candidate, normalizedURL)
		if err == nil {
			return candidate, nil
		}
		if errors.Is(err, storage.ErrShortAlreadyExists) {
			continue
		}
		return "", fmt.Errorf("Ошибка в создании ссылки: %w", err)
	}

	return "", ErrGenerationAttemptsExceeded
}

func (s *Service) Resolve(ctx context.Context, shortCode string) (string, error) {
	trimmed := strings.TrimSpace(shortCode)
	if trimmed == "" {
		return "", ErrInvalidShortCode
	}

	originalURL, err := s.repository.GetOriginalByShort(ctx, trimmed)
	if err != nil {
		return "", err
	}

	return originalURL, nil
}

func normalizeURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrInvalidURL
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return "", ErrInvalidURL
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return "", ErrInvalidURL
	}

	return parsed.String(), nil
}
