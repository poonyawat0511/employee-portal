package profile

import (
	"io"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
)

// Deps are the handler's dependencies.
type Deps struct {
	Service     *Service
	HistoryDays int
}

type Handler struct {
	svc         *Service
	historyDays int
}

func NewHandler(d Deps) *Handler { return &Handler{svc: d.Service, historyDays: d.HistoryDays} }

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

// UpdatePhoto handles PUT /api/me/photo (multipart field "photo").
func (h *Handler) UpdatePhoto(c *fiber.Ctx) error {
	fh, err := c.FormFile("photo")
	if err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "multipart field 'photo' is required")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	// Read one byte past the limit so the service can reject oversize files.
	data, err := io.ReadAll(io.LimitReader(f, MaxPhotoSize+1))
	if err != nil {
		return err
	}
	p, err := h.svc.UpdatePhoto(c.Context(), auth.EmployeeID(c), data)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}

// GetPhoto handles GET /api/employees/:id/photo.
func (h *Handler) GetPhoto(c *fiber.Ctx) error {
	data, mime, err := h.svc.Photo(c.Context(), c.Params("id"))
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	c.Set("Content-Type", mime)
	c.Set("Cache-Control", "private, max-age=86400")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Send(data)
}

// History handles GET /api/me/history: own changes within the display window, newest first.
func (h *Handler) History(c *fiber.Ctx) error {
	since := time.Now().Add(-time.Duration(h.historyDays) * 24 * time.Hour)
	items, err := h.svc.repo.History(c.Context(), auth.EmployeeID(c), since)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(fiber.Map{"days": h.historyDays, "items": items})
}
