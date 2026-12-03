// Package history records profile field changes; shared by profile and skills services.
package history

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// Record inserts one profile_changes row. oldV/newV are marshaled to JSONB (nil -> JSON null).
func Record(ctx context.Context, tx pgx.Tx, employeeID, field string, oldV, newV any) error {
	ob, err := json.Marshal(oldV)
	if err != nil {
		return err
	}
	nb, err := json.Marshal(newV)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO profile_changes (employee_id, field, old_value, new_value) VALUES ($1, $2, $3, $4)`,
		employeeID, field, ob, nb)
	return err
}
