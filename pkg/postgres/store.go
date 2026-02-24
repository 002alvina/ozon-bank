package postgres

import (
	"context"
	"errors"
	"fmt"

	"alvina-test-ozon/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const createSchemaQuery = `
CREATE TABLE IF NOT EXISTS links (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(64) NOT NULL,
    original_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT links_short_code_unique UNIQUE (short_code),
    CONSTRAINT links_original_url_unique UNIQUE (original_url)
);
`

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("Ошибка в создании pgx pool: %w", err)
	}

	store := &Store{pool: pool}
	if err := store.initSchema(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return store, nil
}

func (s *Store) initSchema(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, createSchemaQuery); err != nil {
		return fmt.Errorf("Ошибка в инициализации схемы: %w", err)
	}

	return nil
}

func (s *Store) Create(ctx context.Context, shortCode string, originalURL string) error {
	const query = `INSERT INTO links (short_code, original_url) VALUES ($1, $2)`

	if _, err := s.pool.Exec(ctx, query, shortCode, originalURL); err != nil {
		if storageErr := mapConstraintError(err); storageErr != nil {
			return storageErr
		}
		return fmt.Errorf("Ошибка вставки ссылки: %w", err)
	}

	return nil
}

func (s *Store) GetOriginalByShort(ctx context.Context, shortCode string) (string, error) {
	const query = `SELECT original_url FROM links WHERE short_code = $1`

	var originalURL string
	err := s.pool.QueryRow(ctx, query, shortCode).Scan(&originalURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", storage.ErrNotFound
		}
		return "", fmt.Errorf("Ошибка в поиске ссылки по хешу: %w", err)
	}

	return originalURL, nil
}

func (s *Store) GetShortByOriginal(ctx context.Context, originalURL string) (string, error) {
	const query = `SELECT short_code FROM links WHERE original_url = $1`

	var shortCode string
	err := s.pool.QueryRow(ctx, query, originalURL).Scan(&shortCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", storage.ErrNotFound
		}
		return "", fmt.Errorf("Ошибка в поиске ссылки по хешу: %w", err)
	}

	return shortCode, nil
}

func (s *Store) Close() error {
	s.pool.Close()
	return nil
}

func mapConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}

	switch pgErr.ConstraintName {
	case "links_short_code_unique":
		return storage.ErrShortAlreadyExists
	case "links_original_url_unique":
		return storage.ErrOriginalAlreadyExists
	default:
		return storage.ErrShortAlreadyExists
	}
}
