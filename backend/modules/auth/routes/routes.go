// Package routes registers the auth module's endpoints.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/controller"
)

// Register mounts the public auth routes (no auth middleware).
func Register(public fiber.Router, h *controller.AuthController) {
	public.Post("/auth/login", h.Login)
	public.Post("/auth/logout", h.Logout)
}
