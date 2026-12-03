package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func setup(t *testing.T) (*service.EmployeeService, *pgxpool.Pool, string) {
	pool := testutil.NewDB(t)
	svc := service.NewEmployeeService(pool, repo.NewEmployeeRepo(pool), skillrepo.NewSkillRepo(pool), historyrepo.NewHistoryRepo(pool))
	return svc, pool, testutil.EmployeeID(t, pool, "EMP001")
}

func TestUpdateContact_WritesHistory(t *testing.T) {
	svc, pool, id := setup(t)
	p, err := svc.UpdateContact(context.Background(), id, "phone", " 0899999999 ")
	if err != nil {
		t.Fatal(err)
	}
	if p.Phone != "0899999999" {
		t.Fatalf("phone %q", p.Phone)
	}
	var field, oldV, newV string
	err = pool.QueryRow(context.Background(),
		`SELECT field, old_value #>> '{}', new_value #>> '{}' FROM profile_changes WHERE employee_id=$1`, id).Scan(&field, &oldV, &newV)
	if err != nil {
		t.Fatal(err)
	}
	if field != "phone" || oldV != testutil.Emp1Phone || newV != "0899999999" {
		t.Fatalf("history %q %q %q", field, oldV, newV)
	}
	if n := testutil.CountHistory(t, pool, id); n != 1 {
		t.Fatalf("rows %d", n)
	}
}

func TestUpdateContact_SameValueAfterTrim_NoHistory(t *testing.T) {
	svc, pool, id := setup(t)
	if _, err := svc.UpdateContact(context.Background(), id, "phone", "  "+testutil.Emp1Phone+" "); err != nil {
		t.Fatal(err)
	}
	if n := testutil.CountHistory(t, pool, id); n != 0 {
		t.Fatalf("rows %d", n)
	}
}

func TestUpdateContact_Invalid(t *testing.T) {
	svc, pool, id := setup(t)
	cases := []struct{ name, field, value string }{
		{"invalid email", "email", "not-an-email"},
		{"email with display name", "email", "Bob <bob@example.com>"},
		{"invalid phone", "phone", "12ab"},
		{"address too long", "address", strings.Repeat("a", 501)},
		{"unknown field", "first_name", "Hacker"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := svc.UpdateContact(context.Background(), id, c.field, c.value)
			if !errors.Is(err, apperr.ErrValidation) {
				t.Fatalf("got %v", err)
			}
		})
	}
	if n := testutil.CountHistory(t, pool, id); n != 0 {
		t.Fatalf("rows %d", n)
	}
	p, _ := svc.Get(context.Background(), id)
	if p.FirstName == "Hacker" {
		t.Fatal("name changed")
	}
}

func TestUpdateContact_AddressMaxLengthOK(t *testing.T) {
	svc, _, id := setup(t)
	if _, err := svc.UpdateContact(context.Background(), id, "address", strings.Repeat("a", 500)); err != nil {
		t.Fatal(err)
	}
}
