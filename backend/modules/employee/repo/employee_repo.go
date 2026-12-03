// Package repo reads and writes the employees table.
package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/model"
	skillmodel "github.com/poonyawat0511/employee-portal/backend/modules/skill/model"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

var errEmployeeNotFound = fmt.Errorf("%w: employee not found", apperr.ErrNotFound)

type EmployeeRepo struct{ pool *pgxpool.Pool }

func NewEmployeeRepo(pool *pgxpool.Pool) *EmployeeRepo { return &EmployeeRepo{pool: pool} }

// Get loads a profile without skills (the service adds them).
func (r *EmployeeRepo) Get(ctx context.Context, id string) (model.Profile, error) {
	p := model.Profile{Skills: []skillmodel.Skill{}}
	var hasPhoto bool
	var updatedUnix int64
	err := r.pool.QueryRow(ctx,
		`SELECT id, code, first_name, last_name, phone, email, address,
		        photo IS NOT NULL, extract(epoch FROM updated_at)::bigint
		 FROM employees WHERE id = $1`, id).
		Scan(&p.ID, &p.Code, &p.FirstName, &p.LastName, &p.Phone, &p.Email, &p.Address, &hasPhoto, &updatedUnix)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Profile{}, errEmployeeNotFound
	}
	if err != nil {
		return model.Profile{}, err
	}
	if hasPhoto {
		u := fmt.Sprintf("/api/employees/%s/photo?v=%d", p.ID, updatedUnix)
		p.PhotoURL = &u
	}
	return p, nil
}

// Lock takes a row lock on the employee (inside tx) so concurrent edits serialize.
// Returns ErrNotFound if the employee does not exist.
func (r *EmployeeRepo) Lock(ctx context.Context, q dbx.Querier, id string) error {
	var got string
	err := q.QueryRow(ctx, `SELECT id FROM employees WHERE id = $1 FOR UPDATE`, id).Scan(&got)
	if errors.Is(err, pgx.ErrNoRows) {
		return errEmployeeNotFound
	}
	return err
}

// Contact locks the employee row and returns the current value of a contact column.
// col must come from a fixed allow-list, never from user input.
func (r *EmployeeRepo) Contact(ctx context.Context, q dbx.Querier, id, col string) (string, error) {
	var v string
	err := q.QueryRow(ctx, `SELECT `+col+` FROM employees WHERE id = $1 FOR UPDATE`, id).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errEmployeeNotFound
	}
	return v, err
}

// SetContact writes one contact column. col must come from a fixed allow-list.
func (r *EmployeeRepo) SetContact(ctx context.Context, q dbx.Querier, id, col, value string) error {
	_, err := q.Exec(ctx, `UPDATE employees SET `+col+` = $2, updated_at = now() WHERE id = $1`, id, value)
	return err
}
