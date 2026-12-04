// Package controller holds the photo module's HTTP handlers.
package controller

import (
	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
)

type PhotoController struct{ svc *service.PhotoService }

func NewPhotoController(svc *service.PhotoService) *PhotoController {
	return &PhotoController{svc: svc}
}

// Upload handles PUT /api/me/photo (multipart field "photo").
func (h *PhotoController) Upload(c *fiber.Ctx) error {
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
	data, err := io.ReadAll(io.LimitReader(f, int64(h.svc.MaxBytes())+1))
	if err != nil {
		return err
	}
	p, err := h.svc.Update(c.Context(), middleware.EmployeeID(c), data)
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	return c.JSON(p)
}

// Get handles GET /api/employees/:id/photo.
func (h *PhotoController) Get(c *fiber.Ctx) error {
	data, mime, err := h.svc.Get(c.Context(), c.Params("id"))
	if err != nil {
		return httpx.FromAppErr(c, err)
	}
	c.Set("Content-Type", mime)
	c.Set("Cache-Control", "private, max-age=86400")
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Send(data)
}
