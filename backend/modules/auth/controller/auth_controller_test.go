package controller_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/controller"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/routes"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func newApp(t *testing.T) *fiber.App {
	pool := testutil.NewDB(t)
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	api := app.Group("/api")
	routes.Register(api, controller.NewAuthController(service.NewAuthService(repo.NewAuthRepo(pool), "secret"), false))
	api.Get("/me", middleware.Auth("secret"), func(c *fiber.Ctx) error {
		return c.SendString(middleware.EmployeeID(c))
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
