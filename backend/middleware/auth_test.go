package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/token"
)

func TestMiddleware_NoCookie_401(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Get("/api/me", Auth("secret"), func(c *fiber.Ctx) error { return nil })
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/me", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestMiddleware_ForgedToken_401(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Get("/api/me", Auth("secret"), func(c *fiber.Ctx) error { return nil })
	tok, _ := token.Issue("other", "x", time.Hour)
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: token.CookieName, Value: tok})
	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
