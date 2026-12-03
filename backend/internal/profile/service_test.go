package profile

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
	"github.com/poonyawat0511/employee-portal/backend/internal/testutil"
)

func setup(t *testing.T) (*Service, *pgxpool.Pool, string) {
	pool := testutil.NewDB(t)
	var id string
	if err := pool.QueryRow(context.Background(), `SELECT id FROM employees WHERE code='EMP001'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return NewService(NewRepository(pool), NewPGPhotoStore(pool)), pool, id
}

func countHistory(t *testing.T, pool *pgxpool.Pool, id string) int {
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM profile_changes WHERE employee_id=$1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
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
	if n := countHistory(t, pool, id); n != 1 {
		t.Fatalf("rows %d", n)
	}
}

func TestUpdateContact_SameValueAfterTrim_NoHistory(t *testing.T) {
	svc, pool, id := setup(t)
	if _, err := svc.UpdateContact(context.Background(), id, "phone", "  "+testutil.Emp1Phone+" "); err != nil {
		t.Fatal(err)
	}
	if n := countHistory(t, pool, id); n != 0 {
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
	if n := countHistory(t, pool, id); n != 0 {
		t.Fatalf("rows %d", n)
	}
	p, _ := svc.repo.Get(context.Background(), id)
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
