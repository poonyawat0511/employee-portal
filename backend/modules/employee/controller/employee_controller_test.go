package controller_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/controller"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/routes"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func newApp(t *testing.T) (*fiber.App, *http.Cookie) {
	_, app, ck := newAppWithService(t)
	return app, ck
}

func newAppWithService(t *testing.T) (*service.EmployeeService, *fiber.App, *http.Cookie) {
	pool := testutil.NewDB(t)
	id := testutil.EmployeeID(t, pool, "EMP001")
	svc := service.NewEmployeeService(pool, repo.NewEmployeeRepo(pool), skillrepo.NewSkillRepo(pool), historyrepo.NewHistoryRepo(pool))
	app, api, ck := testutil.AuthedApp(t, id)
	routes.Register(api, controller.NewEmployeeController(svc))
	return svc, app, ck
}

func TestHandler_GetMe_ReturnsNames(t *testing.T) {
	app, ck := newApp(t)
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(ck)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v %v", err, resp)
	}
	var m map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&m)
	if m["firstName"] == "" || m["firstName"] == nil || m["lastName"] == nil || m["code"] != "EMP001" {
		t.Fatalf("body %v", m)
	}
	if m["photoUrl"] != nil {
		t.Fatalf("photoUrl %v", m["photoUrl"])
	}
	if s, ok := m["skills"].([]any); !ok || len(s) != 0 {
		t.Fatalf("skills %v", m["skills"])
	}
}

func TestHandler_UpdateContact(t *testing.T) {
	app, ck := newApp(t)
	put := func(field, body string) *http.Response {
		req := httptest.NewRequest("PUT", "/api/me/contact/"+field, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(ck)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	if r := put("email", `{"value":"new@example.com"}`); r.StatusCode != 200 {
		t.Fatalf("status %d", r.StatusCode)
	}
	r := put("email", `{"value":"bad"}`)
	var e struct{ Error struct{ Code string } }
	_ = json.NewDecoder(r.Body).Decode(&e)
	if r.StatusCode != 400 || e.Error.Code != "validation_error" {
		t.Fatalf("status %d code %q", r.StatusCode, e.Error.Code)
	}
	if r := put("email", `not json`); r.StatusCode != 400 {
		t.Fatalf("bad json status %d", r.StatusCode)
	}
}

func TestHandler_UpdateContact_NameFieldRejected(t *testing.T) {
	svc, app, ck := newAppWithService(t)
	me := func() string {
		req := httptest.NewRequest("GET", "/api/me", nil)
		req.AddCookie(ck)
		resp, _ := app.Test(req)
		var m struct{ ID, FirstName string }
		testutil.DecodeJSON(t, resp, &m)
		p, _ := svc.Get(context.Background(), m.ID)
		return p.FirstName
	}
	before := me()

	req := httptest.NewRequest("PUT", "/api/me/contact/first_name", strings.NewReader(`{"value":"Hacker"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(ck)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var e struct{ Error struct{ Code string } }
	_ = json.NewDecoder(resp.Body).Decode(&e)
	if resp.StatusCode != 400 || e.Error.Code != "validation_error" {
		t.Fatalf("status %d code %q", resp.StatusCode, e.Error.Code)
	}
	if after := me(); after != before {
		t.Fatalf("first name changed %q -> %q", before, after)
	}
}

func TestHandler_NoCookie_401(t *testing.T) {
	app, _ := newApp(t)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/me", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
