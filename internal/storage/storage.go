package storage

import (
	"context"
	"errors"
)

var (
	ErrShortAlreadyExists    = errors.New("Хеш уже существует")
	ErrOriginalAlreadyExists = errors.New("URL уже существует")
	ErrNotFound              = errors.New("Запись не найдена")
)

type Repository interface {
	Create(ctx context.Context, shortCode string, originalURL string) error
	GetOriginalByShort(ctx context.Context, shortCode string) (string, error)
	GetShortByOriginal(ctx context.Context, originalURL string) (string, error)
	Close() error
}
