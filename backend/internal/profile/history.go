package profile

import (
	"context"
	"encoding/json"
	"time"
)

// Change is one recorded profile change.
type Change struct {
	ID        int64           `json:"id"`
	Field     string          `json:"field"`
	OldValue  json.RawMessage `json:"oldValue"`
	NewValue  json.RawMessage `json:"newValue"`
	ChangedAt time.Time       `json:"changedAt"`
}

// History returns the employee's changes made at or after since, newest first.
// Old rows are never deleted; the window is only a display filter.
func (r *Repository) History(ctx context.Context, employeeID string, since time.Time) ([]Change, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, field, old_value, new_value, changed_at
		 FROM profile_changes
		 WHERE employee_id = $1 AND changed_at >= $2
		 ORDER BY changed_at DESC, id DESC`, employeeID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Change{} // never nil: JSON must be [] not null
	for rows.Next() {
		var c Change
		if err := rows.Scan(&c.ID, &c.Field, &c.OldValue, &c.NewValue, &c.ChangedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
