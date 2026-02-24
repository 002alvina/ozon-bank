package memory

import (
	"context"
	"sync"

	"alvina-test-ozon/internal/storage"
)

type Store struct {
	mu              sync.RWMutex
	shortToOriginal map[string]string
	originalToShort map[string]string
}

func New() *Store {
	return &Store{
		shortToOriginal: make(map[string]string),
		originalToShort: make(map[string]string),
	}
}

func (s *Store) Create(_ context.Context, shortCode string, originalURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existingOriginal, ok := s.shortToOriginal[shortCode]; ok {
		if existingOriginal == originalURL {
			return nil
		}
		return storage.ErrShortAlreadyExists
	}

	if existingShort, ok := s.originalToShort[originalURL]; ok {
		if existingShort == shortCode {
			return nil
		}
		return storage.ErrOriginalAlreadyExists
	}

	s.shortToOriginal[shortCode] = originalURL
	s.originalToShort[originalURL] = shortCode

	return nil
}

func (s *Store) GetOriginalByShort(_ context.Context, shortCode string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.shortToOriginal[shortCode]
	if !ok {
		return "", storage.ErrNotFound
	}

	return originalURL, nil
}

func (s *Store) GetShortByOriginal(_ context.Context, originalURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	shortCode, ok := s.originalToShort[originalURL]
	if !ok {
		return "", storage.ErrNotFound
	}

	return shortCode, nil
}

func (s *Store) Close() error {
	return nil
}
