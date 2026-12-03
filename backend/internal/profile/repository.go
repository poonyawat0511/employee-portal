package profile

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
	"github.com/poonyawat0511/employee-portal/backend/internal/skill"
)

// Profile is the employee profile returned to the client.
type Profile struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	FirstName string        `json:"firstName"`
	LastName  string        `json:"lastName"`
	Phone     string        `json:"phone"`
	Email     string        `json:"email"`
	Address   string        `json:"address"`
	PhotoURL  *string       `json:"photoUrl"`
	Skills    []skill.Skill `json:"skills"`
}

type Repository struct {
	pool   *pgxpool.Pool
	skills *skill.Repository
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, skills: skill.NewRepository(pool)}
}

// Get loads a profile. Includes the employee's skills.
func (r *Repository) Get(ctx context.Context, id string) (Profile, error) {
	p := Profile{Skills: []skill.Skill{}}
	var hasPhoto bool
	var updatedUnix int64
	err := r.pool.QueryRow(ctx,
		`SELECT id, code, first_name, last_name, phone, email, address,
		        photo IS NOT NULL, extract(epoch FROM updated_at)::bigint
		 FROM employees WHERE id = $1`, id).
		Scan(&p.ID, &p.Code, &p.FirstName, &p.LastName, &p.Phone, &p.Email, &p.Address, &hasPhoto, &updatedUnix)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, fmt.Errorf("%w: employee not found", apperr.ErrNotFound)
	}
	if err != nil {
		return Profile{}, err
	}
	if hasPhoto {
		u := fmt.Sprintf("/api/employees/%s/photo?v=%d", p.ID, updatedUnix)
		p.PhotoURL = &u
	}
	if p.Skills, err = r.skills.ForEmployee(ctx, r.pool, id); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// WithTx runs fn in a transaction; commits on nil, rolls back otherwise.
func (r *Repository) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after commit
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
