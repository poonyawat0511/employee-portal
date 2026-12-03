package profile

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
)

var phoneRe = regexp.MustCompile(`^\+?[0-9 -]{9,15}$`)

const maxAddressLen = 500

// contactColumns maps allowed field names to DB columns (never build SQL from user input).
var contactColumns = map[string]string{
	"phone":   "phone",
	"email":   "email",
	"address": "address",
}

// validateContact trims value and validates it for field. Returns the trimmed value.
func validateContact(field, value string) (string, error) {
	v := strings.TrimSpace(value)
	switch field {
	case "phone":
		if !phoneRe.MatchString(v) {
			return "", fmt.Errorf("%w: invalid phone number", apperr.ErrValidation)
		}
	case "email":
		a, err := mail.ParseAddress(v)
		if err != nil || a.Address != v {
			return "", fmt.Errorf("%w: invalid email address", apperr.ErrValidation)
		}
	case "address":
		if utf8.RuneCountInString(v) > maxAddressLen {
			return "", fmt.Errorf("%w: address must be at most %d characters", apperr.ErrValidation, maxAddressLen)
		}
	default:
		return "", fmt.Errorf("%w: unknown field", apperr.ErrValidation)
	}
	return v, nil
}
