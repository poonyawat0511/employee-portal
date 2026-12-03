package profile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func insertChange(t *testing.T, svc *Service, empID, field string, age time.Duration) {
	t.Helper()
	_, err := svc.repo.pool.Exec(context.Background(),
		`INSERT INTO profile_changes (employee_id, field, old_value, new_value, changed_at)
		 VALUES ($1, $2, '"a"', '"b"', $3)`, empID, field, time.Now().Add(-age))
	if err != nil {
		t.Fatal(err)
	}
}

func TestHistory_ExcludesOlderThanWindow(t *testing.T) {
	svc, _, id := setup(t)
	insertChange(t, svc, id, "phone", 8*24*time.Hour)
	insertChange(t, svc, id, "email", 24*time.Hour)
	insertChange(t, svc, id, "address", time.Hour)

	got, err := svc.History(context.Background(), id, 7)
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
	var other string
	if err := pool.QueryRow(context.Background(), `SELECT id FROM employees WHERE code='EMP002'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	insertChange(t, svc, id, "phone", time.Hour)
	insertChange(t, svc, other, "email", time.Hour)

	got, err := svc.History(context.Background(), id, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Field != "phone" {
		t.Fatalf("got %+v", got)
	}
}

func TestHistory_EmptyIsArray(t *testing.T) {
	app, ck := newApp(t)
	req := httptest.NewRequest("GET", "/api/me/history", nil)
	req.AddCookie(ck)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("%v %v", err, resp)
	}
	var m map[string]any
	jsonDecode(t, resp, &m)
	items, ok := m["items"].([]any)
	if !ok || len(items) != 0 {
		t.Fatalf("items must be [], got %v", m["items"])
	}
	if m["days"] != float64(7) {
		t.Fatalf("days %v", m["days"])
	}
}

func TestHandler_History_CamelCaseKeys(t *testing.T) {
	svc, _, id := setup(t)
	insertChange(t, svc, id, "phone", time.Hour)
	app, ck := newAppFor(t, svc, id)
	req := httptest.NewRequest("GET", "/api/me/history", nil)
	req.AddCookie(ck)
	resp, _ := app.Test(req)
	var m struct{ Items []map[string]any }
	jsonDecode(t, resp, &m)
	if len(m.Items) != 1 {
		t.Fatalf("%v", m)
	}
	for _, k := range []string{"id", "field", "oldValue", "newValue", "changedAt"} {
		if _, ok := m.Items[0][k]; !ok {
			t.Fatalf("missing key %s in %v", k, m.Items[0])
		}
	}
}

func TestService_History_WindowInDays(t *testing.T) {
	svc, _, id := setup(t)
	insertChange(t, svc, id, "phone", 8*24*time.Hour)
	insertChange(t, svc, id, "email", 24*time.Hour)

	got, err := svc.History(context.Background(), id, 7)
	if err != nil || len(got) != 1 || got[0].Field != "email" {
		t.Fatalf("days=7: %+v, %v", got, err)
	}
	got, err = svc.History(context.Background(), id, 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("days=10: %+v, %v", got, err)
	}
}
