package skill

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
	"github.com/poonyawat0511/employee-portal/backend/internal/history"
)

type Service struct {
	repo *Repository
	pool *pgxpool.Pool
}

func NewService(repo *Repository, pool *pgxpool.Pool) *Service {
	return &Service{repo: repo, pool: pool}
}

// ListActive returns the selectable skills.
func (s *Service) ListActive(ctx context.Context) ([]Skill, error) { return s.repo.Active(ctx) }

func names(skills []Skill) []string {
	out := make([]string, 0, len(skills))
	for _, s := range skills {
		out = append(out, s.Name)
	}
	sort.Strings(out)
	return out
}

// SetEmployeeSkills replaces an employee's skills. Unknown/inactive ids -> ErrValidation.
// Writes one `skills` history row (sorted names) unless the set is unchanged.
func (s *Service) SetEmployeeSkills(ctx context.Context, employeeID string, ids []int) ([]Skill, error) {
	uniq := map[int]bool{}
	var want []int
	for _, id := range ids {
		if !uniq[id] {
			uniq[id] = true
			want = append(want, id)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock the employee row so concurrent PUTs serialize.
	var lockedID string
	err = tx.QueryRow(ctx, `SELECT id FROM employees WHERE id = $1 FOR UPDATE`, employeeID).Scan(&lockedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: employee not found", apperr.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}

	// Validate: every id must be an active skill.
	var chosen []Skill
	if len(want) > 0 {
		rows, err := tx.Query(ctx, `SELECT id, name FROM skills WHERE active AND id = ANY($1)`, want)
		if err != nil {
			return nil, err
		}
		if chosen, err = scanSkills(rows); err != nil {
			return nil, err
		}
		if len(chosen) != len(want) {
			return nil, fmt.Errorf("%w: unknown or inactive skill", apperr.ErrValidation)
		}
	}

	// Compare against everything held, including skills deactivated since (see held).
	old, err := s.repo.held(ctx, tx, employeeID)
	if err != nil {
		return nil, err
	}
	oldNames, newNames := names(old), names(chosen)
	if slices.Equal(oldNames, newNames) {
		return s.repo.ForEmployee(ctx, tx, employeeID)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM employee_skills WHERE employee_id = $1`, employeeID); err != nil {
		return nil, err
	}
	for _, id := range want {
		if _, err := tx.Exec(ctx, `INSERT INTO employee_skills (employee_id, skill_id) VALUES ($1, $2)`, employeeID, id); err != nil {
			return nil, err
		}
	}
	if err := history.Record(ctx, tx, employeeID, "skills", oldNames, newNames); err != nil {
		return nil, err
	}
	result, err := s.repo.ForEmployee(ctx, tx, employeeID)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit(ctx)
}
