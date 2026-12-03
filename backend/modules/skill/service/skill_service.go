// Package service holds the skill module's business logic.
package service

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/model"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

type SkillService struct {
	pool      *pgxpool.Pool
	skills    *repo.SkillRepo
	employees *employeerepo.EmployeeRepo
	history   *historyrepo.HistoryRepo
}

func NewSkillService(pool *pgxpool.Pool, skills *repo.SkillRepo, employees *employeerepo.EmployeeRepo, history *historyrepo.HistoryRepo) *SkillService {
	return &SkillService{pool: pool, skills: skills, employees: employees, history: history}
}

// ListActive returns the selectable skills.
func (s *SkillService) ListActive(ctx context.Context) ([]model.Skill, error) {
	return s.skills.Active(ctx)
}

// Sync makes the skills table match the names from config/skills.yaml.
func (s *SkillService) Sync(ctx context.Context, names []string) error {
	return s.skills.Sync(ctx, names)
}

func names(skills []model.Skill) []string {
	out := make([]string, 0, len(skills))
	for _, s := range skills {
		out = append(out, s.Name)
	}
	sort.Strings(out)
	return out
}

// SetEmployeeSkills replaces an employee's skills. Unknown/inactive ids -> ErrValidation.
// Writes one `skills` history row (sorted names) unless the set is unchanged.
func (s *SkillService) SetEmployeeSkills(ctx context.Context, employeeID string, ids []int) ([]model.Skill, error) {
	uniq := map[int]bool{}
	var want []int
	for _, id := range ids {
		if !uniq[id] {
			uniq[id] = true
			want = append(want, id)
		}
	}

	var result []model.Skill
	err := dbx.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		// Lock the employee row so concurrent PUTs serialize.
		if err := s.employees.Lock(ctx, tx, employeeID); err != nil {
			return err
		}

		// Validate: every id must be an active skill.
		var chosen []model.Skill
		if len(want) > 0 {
			var err error
			if chosen, err = s.skills.ActiveByIDs(ctx, tx, want); err != nil {
				return err
			}
			if len(chosen) != len(want) {
				return fmt.Errorf("%w: unknown or inactive skill", apperr.ErrValidation)
			}
		}

		// Compare against everything held, including skills deactivated since (see Held).
		old, err := s.skills.Held(ctx, tx, employeeID)
		if err != nil {
			return err
		}
		oldNames, newNames := names(old), names(chosen)
		if !slices.Equal(oldNames, newNames) {
			if err := s.skills.Replace(ctx, tx, employeeID, want); err != nil {
				return err
			}
			if err := s.history.Record(ctx, tx, employeeID, "skills", oldNames, newNames); err != nil {
				return err
			}
		}
		result, err = s.skills.ForEmployee(ctx, tx, employeeID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
