// Package controller holds the employee module's HTTP handlers.
package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
)

type EmployeeController struct{ svc *service.EmployeeService }

func NewEmployeeController(svc *service.EmployeeService) *EmployeeController {
	return &EmployeeController{svc: svc}
}

// Me handles GET /api/me.
func (h *EmployeeController) Me(c *fiber.Ctx) error {
	p, err := h.svc.Get(c.Context(), middleware.EmployeeID(c))
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}

// UpdateContact handles PUT /api/me/contact/:field with body {"value": "..."}.
func (h *EmployeeController) UpdateContact(c *fiber.Ctx) error {
	var body struct {
		Value string `json:"value"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid JSON body")
	}
	p, err := h.svc.UpdateContact(c.Context(), middleware.EmployeeID(c), c.Params("field"), body.Value)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}
