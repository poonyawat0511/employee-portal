package controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/controller"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/routes"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func newApp(t *testing.T) (*fiber.App, *http.Cookie, func(field string)) {
	pool := testutil.NewDB(t)
	id := testutil.EmployeeID(t, pool, "EMP001")
	app, api, ck := testutil.AuthedApp(t, id)
	routes.Register(api, controller.NewHistoryController(service.NewHistoryService(repo.NewHistoryRepo(pool)), 7))
	insert := func(field string) {
		_, err := pool.Exec(context.Background(),
			`INSERT INTO profile_changes (employee_id, field, old_value, new_value, changed_at)
			 VALUES ($1, $2, '"a"', '"b"', $3)`, id, field, time.Now().Add(-time.Hour))
		if err != nil {
			t.Fatal(err)
		}
	}
	return app, ck, insert
}

func TestHistory_EmptyIsArray(t *testing.T) {
	app, ck, _ := newApp(t)
	req := httptest.NewRequest("GET", "/api/me/history", nil)
	req.AddCookie(ck)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("%v %v", err, resp)
	}
	var m map[string]any
	testutil.DecodeJSON(t, resp, &m)
	items, ok := m["items"].([]any)
	if !ok || len(items) != 0 {
		t.Fatalf("items must be [], got %v", m["items"])
	}
	if m["days"] != float64(7) {
		t.Fatalf("days %v", m["days"])
	}
}

func TestHandler_History_CamelCaseKeys(t *testing.T) {
	app, ck, insert := newApp(t)
	insert("phone")
	req := httptest.NewRequest("GET", "/api/me/history", nil)
	req.AddCookie(ck)
	resp, _ := app.Test(req)
	var m struct{ Items []map[string]any }
	testutil.DecodeJSON(t, resp, &m)
	if len(m.Items) != 1 {
		t.Fatalf("%v", m)
	}
	for _, k := range []string{"id", "field", "oldValue", "newValue", "changedAt"} {
		if _, ok := m.Items[0][k]; !ok {
			t.Fatalf("missing key %s in %v", k, m.Items[0])
		}
	}
}
