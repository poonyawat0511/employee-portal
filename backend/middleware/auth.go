// Package middleware holds Fiber middleware shared by all modules.
package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/token"
)

// Auth requires a valid token cookie and stores the employee id in Locals.
func Auth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := token.Parse(secret, c.Cookies(token.CookieName))
		if err != nil {
			return httpx.Error(c, fiber.StatusUnauthorized, "unauthorized", "authentication required")
		}
		c.Locals("employeeID", id)
		return c.Next()
	}
}

// EmployeeID returns the authenticated employee id set by Auth.
func EmployeeID(c *fiber.Ctx) string {
	id, _ := c.Locals("employeeID").(string)
	return id
}
