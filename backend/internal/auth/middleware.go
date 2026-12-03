package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

const cookieName = "token"

// Middleware requires a valid token cookie and stores the employee id in Locals.
func Middleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := Parse(secret, c.Cookies(cookieName))
		if err != nil {
			return httpx.Error(c, fiber.StatusUnauthorized, "unauthorized", "authentication required")
		}
		c.Locals("employeeID", id)
		return c.Next()
	}
}

// EmployeeID returns the authenticated employee id set by Middleware.
func EmployeeID(c *fiber.Ctx) string {
	id, _ := c.Locals("employeeID").(string)
	return id
}
