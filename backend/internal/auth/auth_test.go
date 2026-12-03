package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/config"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
	"github.com/poonyawat0511/employee-portal/backend/internal/testutil"
)

func TestIssueParse_RoundTrip(t *testing.T) {
	tok, err := Issue("secret", "emp-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	id, err := Parse("secret", tok)
	if err != nil || id != "emp-1" {
		t.Fatalf("got %q, %v", id, err)
	}
}

func TestParse_Expired(t *testing.T) {
	tok, _ := Issue("secret", "emp-1", -time.Minute)
	if _, err := Parse("secret", tok); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestParse_WrongSecret(t *testing.T) {
	tok, _ := Issue("secret", "emp-1", time.Hour)
	if _, err := Parse("other", tok); err == nil {
		t.Fatal("expected error for wrong secret")
	}
}

func newApp(t *testing.T) *fiber.App {
	pool := testutil.NewDB(t)
	cfg := config.Config{JWTSecret: "secret"}
	h := NewHandler(pool, cfg)
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Post("/api/auth/login", h.Login)
	app.Post("/api/auth/logout", h.Logout)
	app.Get("/api/me", Middleware("secret"), func(c *fiber.Ctx) error {
		return c.SendString(EmployeeID(c))
	})
	return app
}

func login(t *testing.T, app *fiber.App, body string) *http.Response {
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestLogin_Success_SetsHttpOnlyCookie(t *testing.T) {
	app := newApp(t)
	resp := login(t, app, `{"code":"EMP001","password":"Passw0rd!"}`)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var found bool
	for _, c := range resp.Cookies() {
		if c.Name == "token" {
			found = true
			if !c.HttpOnly {
				t.Fatal("cookie must be HttpOnly")
			}
			// cookie must authenticate against the middleware
			req := httptest.NewRequest("GET", "/api/me", nil)
			req.AddCookie(c)
			r2, _ := app.Test(req)
			if r2.StatusCode != 200 {
				t.Fatalf("middleware status %d", r2.StatusCode)
			}
		}
	}
	if !found {
		t.Fatal("token cookie not set")
	}
}

func TestLogin_WrongPassword_401(t *testing.T) {
	app := newApp(t)
	resp := login(t, app, `{"code":"EMP001","password":"nope"}`)
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	unknown := login(t, app, `{"code":"NOPE","password":"nope"}`)
	if unknown.StatusCode != 401 {
		t.Fatalf("unknown code status %d", unknown.StatusCode)
	}
}

func TestMiddleware_NoCookie_401(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Get("/api/me", Middleware("secret"), func(c *fiber.Ctx) error { return nil })
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/me", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestMiddleware_ForgedToken_401(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Get("/api/me", Middleware("secret"), func(c *fiber.Ctx) error { return nil })
	tok, _ := Issue("other", "x", time.Hour)
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: tok})
	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
