package skill

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

func TestHandler_Set_RequiresSkillIDs(t *testing.T) {
	svc, _, _, id := setup(t)
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	app.Put("/api/me/skills", auth.Middleware("secret"), NewHandler(svc).Set)
	tok, _ := auth.Issue("secret", id, time.Hour)
	put := func(body string) int {
		req := httptest.NewRequest("PUT", "/api/me/skills", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "token", Value: tok})
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	for _, b := range []string{`{}`, `{"skillIds":null}`} {
		if s := put(b); s != 400 {
			t.Fatalf("%s -> %d, want 400", b, s)
		}
	}
	if s := put(`{"skillIds":[]}`); s != 200 {
		t.Fatalf("empty array -> %d, want 200", s)
	}
}
