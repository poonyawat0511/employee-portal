// Package service holds the history module's business logic.
package service

import (
	"context"
	"time"

	"github.com/poonyawat0511/employee-portal/backend/modules/history/model"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
)

type HistoryService struct{ repo *repo.HistoryRepo }

func NewHistoryService(r *repo.HistoryRepo) *HistoryService { return &HistoryService{repo: r} }

// List returns the employee's changes from the last `days` days, newest first.
func (s *HistoryService) List(ctx context.Context, employeeID string, days int) ([]model.Change, error) {
	since := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	return s.repo.List(ctx, employeeID, since)
}
