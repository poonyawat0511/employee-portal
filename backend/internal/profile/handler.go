package profile

import (
	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

// Deps are the handler's dependencies.
type Deps struct{ Service *Service }

type Handler struct{ svc *Service }

func NewHandler(d Deps) *Handler { return &Handler{svc: d.Service} }

// Get handles GET /api/me.
func (h *Handler) Get(c *fiber.Ctx) error {
	p, err := h.svc.Get(c.Context(), auth.EmployeeID(c))
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}

// UpdateContact handles PUT /api/me/contact/:field with body {"value": "..."}.
func (h *Handler) UpdateContact(c *fiber.Ctx) error {
	var body struct {
		Value string `json:"value"`
	}
	if err := c.BodyParser(&body); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid JSON body")
	}
	p, err := h.svc.UpdateContact(c.Context(), auth.EmployeeID(c), c.Params("field"), body.Value)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}
