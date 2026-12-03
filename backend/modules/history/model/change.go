// Package model holds the history module's types.
package model

import (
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
