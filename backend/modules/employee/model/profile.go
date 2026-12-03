// Package model holds the employee module's types.
package model

import skillmodel "github.com/poonyawat0511/employee-portal/backend/modules/skill/model"

// Profile is the employee profile returned to the client.
type Profile struct {
	ID        string             `json:"id"`
	Code      string             `json:"code"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Phone     string             `json:"phone"`
	Email     string             `json:"email"`
	Address   string             `json:"address"`
	PhotoURL  *string            `json:"photoUrl"`
	Skills    []skillmodel.Skill `json:"skills"`
}
