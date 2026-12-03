// Package controller holds the skill module's HTTP handlers.
package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
)

type SkillController struct{ svc *service.SkillService }

func NewSkillController(svc *service.SkillService) *SkillController {
	return &SkillController{svc: svc}
}

// List handles GET /api/skills.
func (h *SkillController) List(c *fiber.Ctx) error {
	skills, err := h.svc.ListActive(c.Context())
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(skills)
}

// Set handles PUT /api/me/skills with body {"skillIds":[1,2]}.
func (h *SkillController) Set(c *fiber.Ctx) error {
	var body struct {
		SkillIDs *[]int `json:"skillIds"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid JSON body")
	}
	if body.SkillIDs == nil {
		return httpx.Error(c, fiber.StatusBadRequest, "validation_error", "skillIds is required")
	}
	skills, err := h.svc.SetEmployeeSkills(c.Context(), middleware.EmployeeID(c), *body.SkillIDs)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(skills)
}
