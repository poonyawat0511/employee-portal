// Package testutil provides a migrated, reset test database.
package testutil

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/db"
)

// Seed contact values — keep in sync with internal/db/migrations/0002_seed.up.sql.
const (
	Emp1Phone   = "0812345678"
	Emp1Email   = "somchai.jaidee@example.com"
	Emp1Address = "123 Sukhumvit Rd, Bangkok 10110"
	Emp2Phone   = "0823456789"
	Emp2Email   = "suda.rakdee@example.com"
	Emp2Address = "45 Nimman Rd, Chiang Mai 50200"
	Emp3Phone   = "0834567890"
	Emp3Email   = "anan.meesuk@example.com"
	Emp3Address = "8 Beach Rd, Phuket 83100"
)

// DefaultSkills mirrors config/skills.yaml; NewDB resets the skills table to this list.
var DefaultSkills = []string{"Go", "React", "Flutter", "CI/CD", "TypeScript", "PostgreSQL", "Docker", "Kubernetes"}

// NewDB connects to TEST_DATABASE_URL, migrates, and resets mutable state to seed values.
// Skips the test if TEST_DATABASE_URL is unset.
func NewDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	if err := db.Migrate(url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, `TRUNCATE profile_changes, employee_skills`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	// Ensure the default skill catalog is present and active (tests that Sync may alter it).
	if _, err := pool.Exec(ctx, `UPDATE skills SET active=false`); err != nil {
		t.Fatalf("deactivate skills: %v", err)
	}
	for _, name := range DefaultSkills {
		if _, err := pool.Exec(ctx,
			`INSERT INTO skills (name, active) VALUES ($1, true) ON CONFLICT (name) DO UPDATE SET active=true`, name); err != nil {
			t.Fatalf("seed skill %s: %v", name, err)
		}
	}
	seed := []struct{ code, phone, email, addr string }{
		{"EMP001", Emp1Phone, Emp1Email, Emp1Address},
		{"EMP002", Emp2Phone, Emp2Email, Emp2Address},
		{"EMP003", Emp3Phone, Emp3Email, Emp3Address},
	}
	for _, s := range seed {
		if _, err := pool.Exec(ctx,
			`UPDATE employees SET phone=$2, email=$3, address=$4, photo=NULL, photo_mime=NULL WHERE code=$1`,
			s.code, s.phone, s.email, s.addr); err != nil {
			t.Fatalf("reset %s: %v", s.code, err)
		}
	}
	return pool
}
