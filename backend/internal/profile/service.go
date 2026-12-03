package profile

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
	"github.com/poonyawat0511/employee-portal/backend/internal/history"
)

// MaxPhotoSize is the largest accepted photo (2 MB).
const MaxPhotoSize = 2 * 1024 * 1024

var allowedPhotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

type Service struct {
	repo   *Repository
	photos PhotoStore
}

func NewService(repo *Repository, photos PhotoStore) *Service {
	return &Service{repo: repo, photos: photos}
}

func (s *Service) Get(ctx context.Context, id string) (Profile, error) {
	return s.repo.Get(ctx, id)
}

// UpdateContact validates and updates phone/email/address, recording history, atomically.
func (s *Service) UpdateContact(ctx context.Context, employeeID, field, value string) (Profile, error) {
	v, err := validateContact(field, value)
	if err != nil {
		return Profile{}, err
	}
	col := contactColumns[field] // safe: validateContact rejected unknown fields

	err = s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		var old string
		err := tx.QueryRow(ctx, `SELECT `+col+` FROM employees WHERE id = $1 FOR UPDATE`, employeeID).Scan(&old)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: employee not found", apperr.ErrNotFound)
		}
		if err != nil {
			return err
		}
		if old == v {
			return nil // no-op: no update, no history
		}
		if _, err := tx.Exec(ctx, `UPDATE employees SET `+col+` = $2, updated_at = now() WHERE id = $1`, employeeID, v); err != nil {
			return err
		}
		return history.Record(ctx, tx, employeeID, field, old, v)
	})
	if err != nil {
		return Profile{}, err
	}
	return s.repo.Get(ctx, employeeID)
}

// UpdatePhoto validates size and sniffed type (never the client's), then saves the photo,
// writes history and bumps updated_at in one transaction. History never stores the bytes.
func (s *Service) UpdatePhoto(ctx context.Context, employeeID string, data []byte) (Profile, error) {
	if len(data) > MaxPhotoSize {
		return Profile{}, fmt.Errorf("%w: photo must be at most 2 MB", apperr.ErrTooLarge)
	}
	mime := http.DetectContentType(data)
	if !allowedPhotoTypes[mime] {
		return Profile{}, fmt.Errorf("%w: photo must be JPEG, PNG or WebP", apperr.ErrUnsupportedType)
	}

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		var had bool
		err := tx.QueryRow(ctx, `SELECT photo IS NOT NULL FROM employees WHERE id = $1 FOR UPDATE`, employeeID).Scan(&had)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: employee not found", apperr.ErrNotFound)
		}
		if err != nil {
			return err
		}
		if err := s.photos.Save(ctx, tx, employeeID, data, mime); err != nil {
			return err
		}
		return history.Record(ctx, tx, employeeID, "photo",
			map[string]bool{"updated": had}, map[string]bool{"updated": true})
	})
	if err != nil {
		return Profile{}, err
	}
	return s.repo.Get(ctx, employeeID)
}

// Photo returns the stored photo bytes and mime type.
func (s *Service) Photo(ctx context.Context, employeeID string) ([]byte, string, error) {
	return s.photos.Load(ctx, employeeID)
}

// History returns the employee's changes from the last `days` days, newest first.
func (s *Service) History(ctx context.Context, employeeID string, days int) ([]Change, error) {
	since := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	return s.repo.History(ctx, employeeID, since)
}
