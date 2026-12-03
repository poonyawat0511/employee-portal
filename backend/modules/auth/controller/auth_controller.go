// Package controller holds the auth module's HTTP handlers.
package controller

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/modules/auth/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/token"
)

type AuthController struct {
	svc          *service.AuthService
	cookieSecure bool
}

func NewAuthController(svc *service.AuthService, cookieSecure bool) *AuthController {
	return &AuthController{svc: svc, cookieSecure: cookieSecure}
}

type loginReq struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

// Login handles POST /api/auth/login: verifies code+password and sets the httpOnly token cookie.
func (h *AuthController) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid request body")
	}
	id, tok, err := h.svc.Login(c.Context(), req.Code, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		return httpx.Error(c, fiber.StatusUnauthorized, "invalid_credentials", err.Error())
	}
	if err != nil {
		return err
	}
	h.setCookie(c, tok, time.Now().Add(service.TokenTTL))
	return c.JSON(fiber.Map{"id": id})
}

// Logout handles POST /api/auth/logout: clears the token cookie.
func (h *AuthController) Logout(c *fiber.Ctx) error {
	h.setCookie(c, "", time.Unix(0, 0))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthController) setCookie(c *fiber.Ctx, value string, expires time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     token.CookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.cookieSecure,
	})
}
