// Package service holds the photo module's business logic.
package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	employeemodel "github.com/poonyawat0511/employee-portal/backend/modules/employee/model"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	employeeservice "github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
)

// DefaultMaxPhotoSize is the photo limit when MAX_PHOTO_MB is not set (2 MB).
const DefaultMaxPhotoSize = 2 << 20

var allowedPhotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

type PhotoService struct {
	pool      *pgxpool.Pool
	photos    repo.PhotoStore
	employees *employeerepo.EmployeeRepo
	profiles  *employeeservice.EmployeeService // returns the updated profile
	history   *historyrepo.HistoryRepo
	maxBytes  int // largest accepted photo
}

func NewPhotoService(pool *pgxpool.Pool, photos repo.PhotoStore, employees *employeerepo.EmployeeRepo,
	profiles *employeeservice.EmployeeService, history *historyrepo.HistoryRepo, maxBytes int) *PhotoService {
	return &PhotoService{pool: pool, photos: photos, employees: employees, profiles: profiles, history: history,
		maxBytes: maxBytes}
}

// MaxBytes is the largest accepted photo size in bytes.
func (s *PhotoService) MaxBytes() int { return s.maxBytes }

// Update validates size and sniffed type (never the client's), then saves the photo,
// writes history and bumps updated_at in one transaction. History never stores the bytes.
func (s *PhotoService) Update(ctx context.Context, employeeID string, data []byte) (employeemodel.Profile, error) {
	if len(data) > s.maxBytes {
		return employeemodel.Profile{}, fmt.Errorf("%w: photo must be at most %d MB", apperr.ErrTooLarge, s.maxBytes>>20)
	}
	mime := http.DetectContentType(data)
	if !allowedPhotoTypes[mime] {
		return employeemodel.Profile{}, fmt.Errorf("%w: photo must be JPEG, PNG or WebP", apperr.ErrUnsupportedType)
	}

	err := dbx.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.employees.Lock(ctx, tx, employeeID); err != nil {
			return err
		}
		had, err := s.photos.Exists(ctx, tx, employeeID)
		if err != nil {
			return err
		}
		if err := s.photos.Save(ctx, tx, employeeID, data, mime); err != nil {
			return err
		}
		return s.history.Record(ctx, tx, employeeID, "photo",
			map[string]bool{"updated": had}, map[string]bool{"updated": true})
	})
	if err != nil {
		return employeemodel.Profile{}, err
	}
	return s.profiles.Get(ctx, employeeID)
}

// Get returns the stored photo bytes and mime type.
func (s *PhotoService) Get(ctx context.Context, employeeID string) ([]byte, string, error) {
	return s.photos.Load(ctx, employeeID)
}
