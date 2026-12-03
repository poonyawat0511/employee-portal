// Package service holds the auth module's business logic.
package service

import (
	"context"
	"errors"
	"time"

	"github.com/poonyawat0511/employee-portal/backend/modules/auth/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/token"
	"golang.org/x/crypto/bcrypt"
)

// TokenTTL is how long a login stays valid.
const TokenTTL = 24 * time.Hour

// ErrInvalidCredentials covers both an unknown code and a wrong password, so the
// response never reveals which employee codes exist.
var ErrInvalidCredentials = errors.New("invalid employee code or password")

type AuthService struct {
	repo   *repo.AuthRepo
	secret string
}

func NewAuthService(r *repo.AuthRepo, secret string) *AuthService {
	return &AuthService{repo: r, secret: secret}
}

// Login verifies code+password and returns the employee id and a signed token.
func (s *AuthService) Login(ctx context.Context, code, password string) (id, tok string, err error) {
	id, hash, err := s.repo.Credentials(ctx, code)
	if errors.Is(err, apperr.ErrNotFound) {
		return "", "", ErrInvalidCredentials
	}
	if err != nil {
		return "", "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", "", ErrInvalidCredentials
	}
	tok, err = token.Issue(s.secret, id, TokenTTL)
	if err != nil {
		return "", "", err
	}
	return id, tok, nil
}
