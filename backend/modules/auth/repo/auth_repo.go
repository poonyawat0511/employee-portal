// Package repo reads login credentials from the employees table.
package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
)

type AuthRepo struct{ pool *pgxpool.Pool }

func NewAuthRepo(pool *pgxpool.Pool) *AuthRepo { return &AuthRepo{pool: pool} }

// Credentials returns the employee id and bcrypt hash for an employee code.
func (r *AuthRepo) Credentials(ctx context.Context, code string) (id, hash string, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT id::text, password_hash FROM employees WHERE code = $1`, code).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", apperr.ErrNotFound
	}
	return id, hash, err
}
