// Package skill holds the skill catalog, employee skill selection and config sync.
// It must not import package profile (profile imports skill).
package skill

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Skill is one catalog skill as returned to the client.
type Skill struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Querier is satisfied by both *pgxpool.Pool and pgx.Tx.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func scanSkills(rows pgx.Rows) ([]Skill, error) {
	defer rows.Close()
	out := []Skill{} // non-nil so JSON is [] not null
	for rows.Next() {
		var s Skill
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Active returns active skills ordered by name.
func (r *Repository) Active(ctx context.Context) ([]Skill, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM skills WHERE active ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// ForEmployee returns an employee's active skills ordered by name (pool or tx).
// Skills removed from the config are inactive and hidden here.
func (r *Repository) ForEmployee(ctx context.Context, q Querier, employeeID string) ([]Skill, error) {
	rows, err := q.Query(ctx,
		`SELECT s.id, s.name FROM employee_skills es JOIN skills s ON s.id = es.skill_id
		 WHERE es.employee_id = $1 AND s.active ORDER BY s.name`, employeeID)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// held returns every skill the employee holds, active or not (tx). Used for history,
// so dropping an inactive skill on save is recorded as a removal.
func (r *Repository) held(ctx context.Context, q Querier, employeeID string) ([]Skill, error) {
	rows, err := q.Query(ctx,
		`SELECT s.id, s.name FROM employee_skills es JOIN skills s ON s.id = es.skill_id
		 WHERE es.employee_id = $1 ORDER BY s.name`, employeeID)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}
