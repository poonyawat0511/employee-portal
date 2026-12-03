// Package routes registers the skill module's endpoints.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/controller"
)

// Register mounts the skill routes on the authenticated router.
func Register(protected fiber.Router, h *controller.SkillController) {
	protected.Get("/skills", h.List)
	protected.Put("/me/skills", h.Set)
}
