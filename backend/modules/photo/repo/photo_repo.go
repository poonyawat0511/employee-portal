// Package repo persists employee photos.
package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

// PhotoStore persists photo bytes. Swap the implementation to move to S3/R2/disk.
type PhotoStore interface {
	// Exists reports whether the employee has a photo (inside the caller's tx).
	Exists(ctx context.Context, q dbx.Querier, employeeID string) (bool, error)
	Save(ctx context.Context, q dbx.Querier, employeeID string, data []byte, mime string) error
	Load(ctx context.Context, employeeID string) (data []byte, mime string, err error)
}

// PGPhotoStore stores photos in the employees.photo / photo_mime columns.
type PGPhotoStore struct{ pool *pgxpool.Pool }

func NewPGPhotoStore(pool *pgxpool.Pool) *PGPhotoStore { return &PGPhotoStore{pool: pool} }

func (s *PGPhotoStore) Exists(ctx context.Context, q dbx.Querier, employeeID string) (bool, error) {
	var has bool
	err := q.QueryRow(ctx, `SELECT photo IS NOT NULL FROM employees WHERE id = $1`, employeeID).Scan(&has)
	return has, err
}

func (s *PGPhotoStore) Save(ctx context.Context, q dbx.Querier, employeeID string, data []byte, mime string) error {
	_, err := q.Exec(ctx,
		`UPDATE employees SET photo = $2, photo_mime = $3, updated_at = now() WHERE id = $1`,
		employeeID, data, mime)
	return err
}

func (s *PGPhotoStore) Load(ctx context.Context, employeeID string) ([]byte, string, error) {
	var data []byte
	var mime *string
	err := s.pool.QueryRow(ctx, `SELECT photo, photo_mime FROM employees WHERE id = $1`, employeeID).Scan(&data, &mime)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && data == nil) {
		return nil, "", fmt.Errorf("%w: photo not found", apperr.ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" { // malformed uuid in URL
		return nil, "", fmt.Errorf("%w: photo not found", apperr.ErrNotFound)
	}
	if err != nil {
		return nil, "", err
	}
	if mime == nil {
		return nil, "", fmt.Errorf("%w: photo not found", apperr.ErrNotFound)
	}
	return data, *mime, nil
}
