// Package service holds the employee module's business logic.
package service

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/model"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

type EmployeeService struct {
	pool      *pgxpool.Pool
	employees *repo.EmployeeRepo
	skills    *skillrepo.SkillRepo
	history   *historyrepo.HistoryRepo
}

func NewEmployeeService(pool *pgxpool.Pool, employees *repo.EmployeeRepo, skills *skillrepo.SkillRepo, history *historyrepo.HistoryRepo) *EmployeeService {
	return &EmployeeService{pool: pool, employees: employees, skills: skills, history: history}
}

// Get loads the full profile, including the employee's active skills.
func (s *EmployeeService) Get(ctx context.Context, id string) (model.Profile, error) {
	p, err := s.employees.Get(ctx, id)
	if err != nil {
		return model.Profile{}, err
	}
	if p.Skills, err = s.skills.ForEmployee(ctx, s.pool, id); err != nil {
		return model.Profile{}, err
	}
	return p, nil
}

// UpdateContact validates and updates phone/email/address, recording history, atomically.
func (s *EmployeeService) UpdateContact(ctx context.Context, employeeID, field, value string) (model.Profile, error) {
	v, err := validateContact(field, value)
	if err != nil {
		return model.Profile{}, err
	}
	col := contactColumns[field] // safe: validateContact rejected unknown fields

	err = dbx.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		old, err := s.employees.Contact(ctx, tx, employeeID, col)
		if err != nil {
			return err
		}
		if old == v {
			return nil // no-op: no update, no history
		}
		if err := s.employees.SetContact(ctx, tx, employeeID, col, v); err != nil {
			return err
		}
		return s.history.Record(ctx, tx, employeeID, field, old, v)
	})
	if err != nil {
		return model.Profile{}, err
	}
	return s.Get(ctx, employeeID)
}
