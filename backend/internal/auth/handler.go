package auth

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/config"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
	"golang.org/x/crypto/bcrypt"
)

const tokenTTL = 24 * time.Hour

type Handler struct {
	pool *pgxpool.Pool
	cfg  config.Config
}

func NewHandler(pool *pgxpool.Pool, cfg config.Config) *Handler {
	return &Handler{pool: pool, cfg: cfg}
}

type loginReq struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

func invalidCreds(c *fiber.Ctx) error {
	return httpx.Error(c, fiber.StatusUnauthorized, "invalid_credentials", "invalid employee code or password")
}

// Login verifies code+password and sets the httpOnly token cookie.
func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "bad_request", "invalid request body")
	}
	var id, hash string
	err := h.pool.QueryRow(c.Context(),
		`SELECT id::text, password_hash FROM employees WHERE code = $1`, req.Code).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return invalidCreds(c) // same response as a bad password: don't reveal which codes exist
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		return invalidCreds(c)
	}
	tok, err := Issue(h.cfg.JWTSecret, id, tokenTTL)
	if err != nil {
		return err
	}
	c.Cookie(&fiber.Cookie{
		Name:     cookieName,
		Value:    tok,
		Path:     "/",
		Expires:  time.Now().Add(tokenTTL),
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.cfg.CookieSecure,
	})
	return c.JSON(fiber.Map{"id": id})
}

// Logout clears the token cookie.
func (h *Handler) Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.cfg.CookieSecure,
	})
	return c.SendStatus(fiber.StatusNoContent)
}
