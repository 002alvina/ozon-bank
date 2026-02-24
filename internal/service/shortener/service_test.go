package shortener

import (
	"context"
	"errors"
	"testing"

	"alvina-test-ozon/internal/storage"
	"alvina-test-ozon/internal/storage/memory"
)

func TestServiceCreateShortAndResolve(t *testing.T) {
	repo := memory.New()
	generator, err := NewHashGenerator(10, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
	if err != nil {
		t.Fatalf("NewHashGenerator вернул ошибку: %v", err)
	}

	svc := NewService(repo, generator)
	ctx := context.Background()

	code, err := svc.CreateShort(ctx, "https://example.com/somewhere")
	if err != nil {
		t.Fatalf("CreateShort вернул ошибку: %v", err)
	}

	original, err := svc.Resolve(ctx, code)
	if err != nil {
		t.Fatalf("Resolve вернул ошибку: %v", err)
	}

	if original != "https://example.com/somewhere" {
		t.Fatalf("Полученный урл не совпал %q", original)
	}
}

func TestServiceReturnsExistingShortCodeForSameURL(t *testing.T) {
	repo := memory.New()
	generator, err := NewHashGenerator(10, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
	if err != nil {
		t.Fatalf("NewHashGenerator вернул ошибку: %v", err)
	}

	svc := NewService(repo, generator)
	ctx := context.Background()

	first, err := svc.CreateShort(ctx, "https://example.com/page")
	if err != nil {
		t.Fatalf("Первый CreateShort вернул ошибку: %v", err)
	}

	second, err := svc.CreateShort(ctx, "https://example.com/page")
	if err != nil {
		t.Fatalf("Второй CreateShort вернул ошибку: %v", err)
	}

	if first != second {
		t.Fatalf("Ожидались одинаковые результаты %q и %q", first, second)
	}
}

func TestServiceValidation(t *testing.T) {
	repo := memory.New()
	generator, _ := NewHashGenerator(10, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
	svc := NewService(repo, generator)

	_, err := svc.CreateShort(context.Background(), "not-a-url")
	if !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("Ожидалось ErrInvalidURL, получили %v", err)
	}

	_, err = svc.Resolve(context.Background(), "")
	if !errors.Is(err, ErrInvalidShortCode) {
		t.Fatalf("Ожидалось ErrInvalidShortCode, получили %v", err)
	}

	_, err = svc.Resolve(context.Background(), "unknown")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Ожидалось storage.ErrNotFound, получили %v", err)
	}
}
