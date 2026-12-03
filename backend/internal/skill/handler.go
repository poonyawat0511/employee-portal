package skill

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// List handles GET /api/skills.
func (h *Handler) List(c *fiber.Ctx) error {
	skills, err := h.svc.ListActive(c.Context())
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(skills)
}

// Set handles PUT /api/me/skills with body {"skillIds":[1,2]}.
func (h *Handler) Set(c *fiber.Ctx) error {
	var body struct {
		SkillIDs *[]int `json:"skillIds"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid JSON body")
	}
	if body.SkillIDs == nil {
		return httpx.Error(c, fiber.StatusBadRequest, "validation_error", "skillIds is required")
	}
	skills, err := h.svc.SetEmployeeSkills(c.Context(), auth.EmployeeID(c), *body.SkillIDs)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(skills)
}
