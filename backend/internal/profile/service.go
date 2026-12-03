package profile

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
	"github.com/poonyawat0511/employee-portal/backend/internal/history"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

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
