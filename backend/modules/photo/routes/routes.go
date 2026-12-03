// Package routes registers the photo module's endpoints.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/controller"
)

// Register mounts the photo routes on the authenticated router.
func Register(protected fiber.Router, h *controller.PhotoController) {
	protected.Put("/me/photo", h.Upload)
	protected.Get("/employees/:id/photo", h.Get)
}
