package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func setup(t *testing.T) (*service.SkillService, *repo.SkillRepo, *pgxpool.Pool, string) {
	pool := testutil.NewDB(t)
	r := repo.NewSkillRepo(pool)
	svc := service.NewSkillService(pool, r, employeerepo.NewEmployeeRepo(pool), historyrepo.NewHistoryRepo(pool))
	return svc, r, pool, testutil.EmployeeID(t, pool, "EMP001")
}

func idsOf(t *testing.T, r *repo.SkillRepo, names ...string) []int {
	t.Helper()
	all, err := r.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, n := range names {
		for _, s := range all {
			if s.Name == n {
				ids = append(ids, s.ID)
			}
		}
	}
	if len(ids) != len(names) {
		t.Fatalf("could not resolve %v", names)
	}
	return ids
}

func historyRows(t *testing.T, pool *pgxpool.Pool, id string) (n int, oldV, newV string) {
	t.Helper()
	ctx := context.Background()
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM profile_changes WHERE employee_id=$1 AND field='skills'`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n > 0 {
		if err := pool.QueryRow(ctx, `SELECT old_value::text, new_value::text FROM profile_changes
			WHERE employee_id=$1 AND field='skills' ORDER BY id DESC LIMIT 1`, id).Scan(&oldV, &newV); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "s.yaml")
	_ = os.WriteFile(p, []byte("skills: [' Go ', React, Go, '']\n"), 0o644)
	got, err := service.LoadFile(p)
	if err != nil || !reflect.DeepEqual(got, []string{"Go", "React"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	_ = os.WriteFile(p, []byte("skills: []\n"), 0o644)
	if _, err := service.LoadFile(p); err == nil {
		t.Fatal("want error on empty")
	}
}

func TestSync_DeactivatesRemoved(t *testing.T) {
	_, r, pool, _ := setup(t)
	ctx := context.Background()
	t.Cleanup(func() { _ = r.Sync(ctx, testutil.DefaultSkills) })

	if err := r.Sync(ctx, []string{"Go", "React"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Sync(ctx, []string{"Go"}); err != nil {
		t.Fatal(err)
	}
	active, err := r.Active(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].Name != "Go" {
		t.Fatalf("active = %v", active)
	}
	var isActive bool
	if err := pool.QueryRow(ctx, `SELECT active FROM skills WHERE name='React'`).Scan(&isActive); err != nil || isActive {
		t.Fatalf("React should exist and be inactive (err=%v active=%v)", err, isActive)
	}
}

func TestSetSkills_WritesHistoryWithNames(t *testing.T) {
	svc, r, pool, id := setup(t)
	ctx := context.Background()
	got, err := svc.SetEmployeeSkills(ctx, id, idsOf(t, r, "React", "Go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	n, o, nw := historyRows(t, pool, id)
	if n != 1 || o != "[]" || nw != `["Go", "React"]` {
		t.Fatalf("history n=%d old=%s new=%s", n, o, nw)
	}
	if _, err := svc.SetEmployeeSkills(ctx, id, idsOf(t, r, "Docker")); err != nil {
		t.Fatal(err)
	}
	n, o, nw = historyRows(t, pool, id)
	if n != 2 || o != `["Go", "React"]` || nw != `["Docker"]` {
		t.Fatalf("history n=%d old=%s new=%s", n, o, nw)
	}
}

func TestSetSkills_InactiveID_Rejected(t *testing.T) {
	svc, r, pool, id := setup(t)
	ctx := context.Background()
	t.Cleanup(func() { _ = r.Sync(ctx, testutil.DefaultSkills) })
	ids := idsOf(t, r, "React")
	if err := r.Sync(ctx, []string{"Go"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]int{ids, {999999}} {
		if _, err := svc.SetEmployeeSkills(ctx, id, bad); !errors.Is(err, apperr.ErrValidation) {
			t.Fatalf("ids %v: err = %v", bad, err)
		}
	}
	if n, _, _ := historyRows(t, pool, id); n != 0 {
		t.Fatalf("history rows = %d", n)
	}
}

func TestSetSkills_DuplicateIDs_Deduped(t *testing.T) {
	svc, r, _, id := setup(t)
	g := idsOf(t, r, "Go")[0]
	got, err := svc.SetEmployeeSkills(context.Background(), id, []int{g, g, g})
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestSetSkills_Empty_Clears(t *testing.T) {
	svc, r, pool, id := setup(t)
	ctx := context.Background()
	_, _ = svc.SetEmployeeSkills(ctx, id, idsOf(t, r, "Go"))
	got, err := svc.SetEmployeeSkills(ctx, id, []int{})
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %#v, %v", got, err)
	}
	if n, _, nw := historyRows(t, pool, id); n != 2 || nw != "[]" {
		t.Fatalf("n=%d new=%s", n, nw)
	}
}

func TestSetSkills_Unchanged_NoHistory(t *testing.T) {
	svc, r, pool, id := setup(t)
	ctx := context.Background()
	ids := idsOf(t, r, "Go", "React")
	_, _ = svc.SetEmployeeSkills(ctx, id, ids)
	if _, err := svc.SetEmployeeSkills(ctx, id, []int{ids[1], ids[0]}); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := historyRows(t, pool, id); n != 1 {
		t.Fatalf("history rows = %d, want 1", n)
	}
}

// Names containing spaces must not make distinct sets compare equal.
func TestSetSkills_NamesWithSpaces_NotConfused(t *testing.T) {
	svc, _, pool, id := setup(t)
	ctx := context.Background()
	var ids []int
	for _, n := range []string{"Bar Foo", "Foo", "Bar"} {
		var sid int
		if err := pool.QueryRow(ctx, `INSERT INTO skills (name, active) VALUES ($1, true) ON CONFLICT (name) DO UPDATE SET active=true RETURNING id`, n).Scan(&sid); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, sid)
	}
	if _, err := svc.SetEmployeeSkills(ctx, id, ids[:1]); err != nil { // ["Bar Foo"]
		t.Fatal(err)
	}
	got, err := svc.SetEmployeeSkills(ctx, id, ids[1:]) // ["Foo","Bar"]
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("skills %v", got)
	}
	if n, _, _ := historyRows(t, pool, id); n != 2 {
		t.Fatalf("history rows = %d, want 2", n)
	}
}

func TestSetSkills_UnknownEmployee_NotFound(t *testing.T) {
	svc, _, _, _ := setup(t)
	_, err := svc.SetEmployeeSkills(context.Background(), "00000000-0000-0000-0000-000000000000", []int{})
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestSetSkills_DroppedInactiveSkill_HiddenAndRecorded(t *testing.T) {
	svc, r, pool, id := setup(t)
	ctx := context.Background()
	t.Cleanup(func() { _ = r.Sync(ctx, testutil.DefaultSkills) })

	both := idsOf(t, r, "Go", "React")
	if _, err := svc.SetEmployeeSkills(ctx, id, both); err != nil {
		t.Fatal(err)
	}
	// React is removed from the config: hidden from the profile, still held in the DB.
	if err := r.Sync(ctx, []string{"Go"}); err != nil {
		t.Fatal(err)
	}
	got, err := r.ForEmployee(ctx, pool, id)
	if err != nil || len(got) != 1 || got[0].Name != "Go" {
		t.Fatalf("profile skills = %v, %v", got, err)
	}
	// Saving only the visible skill succeeds and records the removal of React.
	if _, err := svc.SetEmployeeSkills(ctx, id, idsOf(t, r, "Go")); err != nil {
		t.Fatal(err)
	}
	n, o, nw := historyRows(t, pool, id)
	if n != 2 || o != `["Go", "React"]` || nw != `["Go"]` {
		t.Fatalf("history n=%d old=%s new=%s", n, o, nw)
	}
	var held int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM employee_skills WHERE employee_id=$1`, id).Scan(&held); err != nil || held != 1 {
		t.Fatalf("held rows = %d, %v", held, err)
	}
}
