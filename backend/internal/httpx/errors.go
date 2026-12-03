package httpx

import (
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
)

type errBody struct {
	Error errDetail `json:"error"`
}
type errDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error writes the standard error envelope.
func Error(c *fiber.Ctx, status int, code, msg string) error {
	return c.Status(status).JSON(errBody{Error: errDetail{Code: code, Message: msg}})
}

// ErrorHandler is the Fiber global error handler.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code := "error"
		switch fe.Code {
		case fiber.StatusNotFound:
			code = "not_found"
		case fiber.StatusMethodNotAllowed:
			code = "method_not_allowed"
		case fiber.StatusRequestEntityTooLarge:
			code = "too_large"
		case fiber.StatusBadRequest:
			code = "bad_request"
		case fiber.StatusUnauthorized:
			code = "unauthorized"
		}
		return Error(c, fe.Code, code, fe.Message)
	}
	log.Printf("internal error: %v", err)
	return Error(c, fiber.StatusInternalServerError, "internal", "internal server error")
}

// FromAppErr maps apperr sentinels to HTTP responses; anything else is a 500.
func FromAppErr(c *fiber.Ctx, err error) error {
	status, code := fiber.StatusInternalServerError, "internal"
	switch {
	case errors.Is(err, apperr.ErrValidation):
		status, code = fiber.StatusBadRequest, "validation_error"
	case errors.Is(err, apperr.ErrNotFound):
		status, code = fiber.StatusNotFound, "not_found"
	case errors.Is(err, apperr.ErrTooLarge):
		status, code = fiber.StatusRequestEntityTooLarge, "too_large"
	case errors.Is(err, apperr.ErrUnsupportedType):
		status, code = fiber.StatusUnsupportedMediaType, "unsupported_type"
	default:
		log.Printf("internal error: %v", err)
		return Error(c, status, code, "internal server error")
	}
	// wrapped text looks like "validation_error: first name required"; strip the sentinel prefix.
	msg := strings.TrimPrefix(err.Error(), "validation_error: ")
	for _, p := range []string{"not_found: ", "too_large: ", "unsupported_type: "} {
		msg = strings.TrimPrefix(msg, p)
	}
	return Error(c, status, code, msg)
}
