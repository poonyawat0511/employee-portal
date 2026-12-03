// Package model holds the skill module's types.
package model

// Skill is one catalog skill as returned to the client.
type Skill struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
