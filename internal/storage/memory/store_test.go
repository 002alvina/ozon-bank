package memory

import (
	"context"
	"errors"
	"testing"

	"alvina-test-ozon/internal/storage"
)

func TestStoreCRUD(t *testing.T) {
	store := New()
	ctx := context.Background()

	err := store.Create(ctx, "aB3dE5fG7_", "https://example.com")
	if err != nil {
		t.Fatalf("Create вернул ошибку: %v", err)
	}

	originalURL, err := store.GetOriginalByShort(ctx, "aB3dE5fG7_")
	if err != nil {
		t.Fatalf("GetOriginalByShort вернул ошибку: %v", err)
	}

	if originalURL != "https://example.com" {
		t.Fatalf("Ожидалось совпадение оригинального URL, %q", originalURL)
	}

	shortCode, err := store.GetShortByOriginal(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("GetShortByOriginal вернул ошибку: %v", err)
	}

	if shortCode != "aB3dE5fG7_" {
		t.Fatalf("Ожидалось совпадение хеша, %q", shortCode)
	}
}

func TestStoreConflicts(t *testing.T) {
	store := New()
	ctx := context.Background()

	if err := store.Create(ctx, "AAAAAAAAAA", "https://example.com/first"); err != nil {
		t.Fatalf("Create вернул ошибку: %v", err)
	}

	err := store.Create(ctx, "AAAAAAAAAA", "https://example.com/second")
	if !errors.Is(err, storage.ErrShortAlreadyExists) {
		t.Fatalf("Ожидалось ErrShortAlreadyExists, получили %v", err)
	}

	err = store.Create(ctx, "BBBBBBBBBB", "https://example.com/first")
	if !errors.Is(err, storage.ErrOriginalAlreadyExists) {
		t.Fatalf("Ожидалось ErrOriginalAlreadyExists, получили %v", err)
	}
}
