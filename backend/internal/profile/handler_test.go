package profile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

func newApp(t *testing.T) (*fiber.App, *http.Cookie) {
	svc, _, id := setup(t)
	return newAppFor(t, svc, id)
}

func newAppFor(t *testing.T, svc *Service, id string) (*fiber.App, *http.Cookie) {
	h := NewHandler(Deps{Service: svc, HistoryDays: 7})
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	api := app.Group("/api", auth.Middleware("secret"))
	api.Get("/me", h.Get)
	api.Put("/me/contact/:field", h.UpdateContact)
	api.Put("/me/photo", h.UpdatePhoto)
	api.Get("/employees/:id/photo", h.GetPhoto)
	api.Get("/me/history", h.History)
	tok, _ := auth.Issue("secret", id, time.Hour)
	return app, &http.Cookie{Name: "token", Value: tok}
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
	svc, _, id := setup(t)
	app, ck := newAppFor(t, svc, id)
	before, _ := svc.Get(context.Background(), id)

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
	after, _ := svc.Get(context.Background(), id)
	if after.FirstName != before.FirstName {
		t.Fatalf("first name changed %q -> %q", before.FirstName, after.FirstName)
	}
}

func TestHandler_NoCookie_401(t *testing.T) {
	app, _ := newApp(t)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/me", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func jsonDecode(t *testing.T, r *http.Response, v any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}
