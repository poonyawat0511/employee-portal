// Package repo reads and writes the profile_changes table.
package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/model"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

type HistoryRepo struct{ pool *pgxpool.Pool }

func NewHistoryRepo(pool *pgxpool.Pool) *HistoryRepo { return &HistoryRepo{pool: pool} }

// Record inserts one profile_changes row. oldV/newV are marshaled to JSONB (nil -> JSON null).
// Other modules call it with their own transaction so the change and its history commit together.
func (r *HistoryRepo) Record(ctx context.Context, q dbx.Querier, employeeID, field string, oldV, newV any) error {
	ob, err := json.Marshal(oldV)
	if err != nil {
		return err
	}
	nb, err := json.Marshal(newV)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx,
		`INSERT INTO profile_changes (employee_id, field, old_value, new_value) VALUES ($1, $2, $3, $4)`,
		employeeID, field, ob, nb)
	return err
}

// List returns the employee's changes made at or after since, newest first.
// Old rows are never deleted; the window is only a display filter.
func (r *HistoryRepo) List(ctx context.Context, employeeID string, since time.Time) ([]model.Change, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, field, old_value, new_value, changed_at
		 FROM profile_changes
		 WHERE employee_id = $1 AND changed_at >= $2
		 ORDER BY changed_at DESC, id DESC`, employeeID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Change{} // never nil: JSON must be [] not null
	for rows.Next() {
		var c model.Change
		if err := rows.Scan(&c.ID, &c.Field, &c.OldValue, &c.NewValue, &c.ChangedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
