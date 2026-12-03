package skill

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.yaml.in/yaml/v3"
)

// LoadFile reads the skill names (yaml key `skills`), trimmed and de-duplicated; errors if none.
func LoadFile(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Skills []string `yaml:"skills"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	seen := map[string]bool{}
	var names []string
	for _, n := range f.Skills {
		n = strings.TrimSpace(n)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		names = append(names, n)
	}
	if len(names) == 0 {
		return nil, errors.New("skills file has no skills")
	}
	return names, nil
}

// Sync makes the skills table match names: listed -> active, everything else -> inactive.
func Sync(ctx context.Context, pool *pgxpool.Pool, names []string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE skills SET active = false WHERE NOT (name = ANY($1))`, names); err != nil {
		return err
	}
	for _, n := range names {
		if _, err := tx.Exec(ctx,
			`INSERT INTO skills (name, active) VALUES ($1, true)
			 ON CONFLICT (name) DO UPDATE SET active = true`, n); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
