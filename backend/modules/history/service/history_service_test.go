package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func setup(t *testing.T) (*service.HistoryService, *pgxpool.Pool, string) {
	pool := testutil.NewDB(t)
	return service.NewHistoryService(repo.NewHistoryRepo(pool)), pool, testutil.EmployeeID(t, pool, "EMP001")
}

func insertChange(t *testing.T, pool *pgxpool.Pool, empID, field string, age time.Duration) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO profile_changes (employee_id, field, old_value, new_value, changed_at)
		 VALUES ($1, $2, '"a"', '"b"', $3)`, empID, field, time.Now().Add(-age))
	if err != nil {
		t.Fatal(err)
	}
}

func TestHistory_ExcludesOlderThanWindow(t *testing.T) {
	svc, pool, id := setup(t)
	insertChange(t, pool, id, "phone", 8*24*time.Hour)
	insertChange(t, pool, id, "email", 24*time.Hour)
	insertChange(t, pool, id, "address", time.Hour)

	got, err := svc.List(context.Background(), id, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Field != "address" || got[1].Field != "email" {
		t.Fatalf("want [address email] newest first, got %+v", got)
	}
	if string(got[0].OldValue) != `"a"` || string(got[0].NewValue) != `"b"` {
		t.Fatalf("values %s %s", got[0].OldValue, got[0].NewValue)
	}
}

func TestHistory_OnlyOwnEmployee(t *testing.T) {
	svc, pool, id := setup(t)
	other := testutil.EmployeeID(t, pool, "EMP002")
	insertChange(t, pool, id, "phone", time.Hour)
	insertChange(t, pool, other, "email", time.Hour)

	got, err := svc.List(context.Background(), id, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Field != "phone" {
		t.Fatalf("got %+v", got)
	}
}

func TestService_History_WindowInDays(t *testing.T) {
	svc, pool, id := setup(t)
	insertChange(t, pool, id, "phone", 8*24*time.Hour)
	insertChange(t, pool, id, "email", 24*time.Hour)

	got, err := svc.List(context.Background(), id, 7)
	if err != nil || len(got) != 1 || got[0].Field != "email" {
		t.Fatalf("days=7: %+v, %v", got, err)
	}
	got, err = svc.List(context.Background(), id, 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("days=10: %+v, %v", got, err)
	}
}
