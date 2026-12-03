// Package skill holds skill types and (from Task 4) the skills repository/service.
package skill

// Skill is one catalog skill as returned to the client.
type Skill struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
