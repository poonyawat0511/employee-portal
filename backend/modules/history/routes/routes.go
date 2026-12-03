// Package routes registers the history module's endpoints.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/controller"
)

// Register mounts the history routes on the authenticated router.
func Register(protected fiber.Router, h *controller.HistoryController) {
	protected.Get("/me/history", h.List)
}
