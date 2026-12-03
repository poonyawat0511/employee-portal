// Package controller holds the history module's HTTP handlers.
package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/modules/history/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
)

type HistoryController struct {
	svc  *service.HistoryService
	days int // display window, from HISTORY_DAYS
}

func NewHistoryController(svc *service.HistoryService, days int) *HistoryController {
	return &HistoryController{svc: svc, days: days}
}

// List handles GET /api/me/history: own changes within the display window, newest first.
func (h *HistoryController) List(c *fiber.Ctx) error {
	items, err := h.svc.List(c.Context(), middleware.EmployeeID(c), h.days)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(fiber.Map{"days": h.days, "items": items})
}
