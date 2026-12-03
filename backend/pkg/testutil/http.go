package testutil

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/token"
)

// Secret is the JWT secret AuthedApp signs and verifies with.
const Secret = "secret"

// EmployeeID returns the UUID of the seeded employee with the given code.
func EmployeeID(t *testing.T, pool *pgxpool.Pool, code string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `SELECT id FROM employees WHERE code=$1`, code).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// AuthedApp returns an app whose /api group requires auth, plus a cookie logged in as id.
// Mount the module's routes on the returned router.
func AuthedApp(t *testing.T, id string) (*fiber.App, fiber.Router, *http.Cookie) {
	t.Helper()
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	api := app.Group("/api", middleware.Auth(Secret))
	tok, err := token.Issue(Secret, id, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return app, api, &http.Cookie{Name: token.CookieName, Value: tok}
}

// DecodeJSON decodes the response body into v.
func DecodeJSON(t *testing.T, r *http.Response, v any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}

// CountHistory returns how many profile_changes rows the employee has.
func CountHistory(t *testing.T, pool *pgxpool.Pool, id string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM profile_changes WHERE employee_id=$1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
