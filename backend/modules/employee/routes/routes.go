// Package routes registers the employee module's endpoints.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/controller"
)

// Register mounts the employee routes on the authenticated router.
func Register(protected fiber.Router, h *controller.EmployeeController) {
	protected.Get("/me", h.Me)
	protected.Put("/me/contact/:field", h.UpdateContact)
}
