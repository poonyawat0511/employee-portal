// Package repo reads and writes the skills and employee_skills tables.
package repo

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/model"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

type SkillRepo struct{ pool *pgxpool.Pool }

func NewSkillRepo(pool *pgxpool.Pool) *SkillRepo { return &SkillRepo{pool: pool} }

func scanSkills(rows pgx.Rows) ([]model.Skill, error) {
	defer rows.Close()
	out := []model.Skill{} // non-nil so JSON is [] not null
	for rows.Next() {
		var s model.Skill
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Active returns active skills ordered by name.
func (r *SkillRepo) Active(ctx context.Context) ([]model.Skill, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM skills WHERE active ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// ActiveByIDs returns the active skills among ids. A shorter result means some id
// is unknown or inactive.
func (r *SkillRepo) ActiveByIDs(ctx context.Context, q dbx.Querier, ids []int) ([]model.Skill, error) {
	rows, err := q.Query(ctx, `SELECT id, name FROM skills WHERE active AND id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// ForEmployee returns an employee's active skills ordered by name (pool or tx).
// Skills removed from the config are inactive and hidden here.
func (r *SkillRepo) ForEmployee(ctx context.Context, q dbx.Querier, employeeID string) ([]model.Skill, error) {
	rows, err := q.Query(ctx,
		`SELECT s.id, s.name FROM employee_skills es JOIN skills s ON s.id = es.skill_id
		 WHERE es.employee_id = $1 AND s.active ORDER BY s.name`, employeeID)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// Held returns every skill the employee holds, active or not. Used for history,
// so dropping an inactive skill on save is recorded as a removal.
func (r *SkillRepo) Held(ctx context.Context, q dbx.Querier, employeeID string) ([]model.Skill, error) {
	rows, err := q.Query(ctx,
		`SELECT s.id, s.name FROM employee_skills es JOIN skills s ON s.id = es.skill_id
		 WHERE es.employee_id = $1 ORDER BY s.name`, employeeID)
	if err != nil {
		return nil, err
	}
	return scanSkills(rows)
}

// Replace sets the employee's skills to exactly ids.
func (r *SkillRepo) Replace(ctx context.Context, q dbx.Querier, employeeID string, ids []int) error {
	if _, err := q.Exec(ctx, `DELETE FROM employee_skills WHERE employee_id = $1`, employeeID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := q.Exec(ctx, `INSERT INTO employee_skills (employee_id, skill_id) VALUES ($1, $2)`, employeeID, id); err != nil {
			return err
		}
	}
	return nil
}

// Sync makes the skills table match names: listed -> active, everything else -> inactive.
func (r *SkillRepo) Sync(ctx context.Context, names []string) error {
	return dbx.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE skills SET active = false WHERE NOT (name = ANY($1))`, names); err != nil {
			return err
		}
		for _, n := range names {
			if _, err := tx.Exec(ctx,
				`INSERT INTO skills (name, active) VALUES ($1, true)
				 ON CONFLICT (name) DO UPDATE SET active = true`, n); err != nil {
				return err
			}
		}
		return nil
	})
}
