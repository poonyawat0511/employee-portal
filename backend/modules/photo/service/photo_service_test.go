package service_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	employeeservice "github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/service"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/apperr"
	"github.com/poonyawat0511/employee-portal/backend/pkg/dbx"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

var pngHeader = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// failingStore always fails on Save, after Update has started its transaction.
type failingStore struct{ repo.PhotoStore }

func (failingStore) Save(context.Context, dbx.Querier, string, []byte, string) error {
	return errors.New("disk full")
}

func newService(pool *pgxpool.Pool, store repo.PhotoStore) *service.PhotoService {
	employees := employeerepo.NewEmployeeRepo(pool)
	history := historyrepo.NewHistoryRepo(pool)
	profiles := employeeservice.NewEmployeeService(pool, employees, skillrepo.NewSkillRepo(pool), history)
	return service.NewPhotoService(pool, store, employees, profiles, history, service.DefaultMaxPhotoSize)
}

func setup(t *testing.T) (*service.PhotoService, *pgxpool.Pool, string) {
	pool := testutil.NewDB(t)
	return newService(pool, repo.NewPGPhotoStore(pool)), pool, testutil.EmployeeID(t, pool, "EMP001")
}

func photoState(t *testing.T, pool *pgxpool.Pool, id string) (hasPhoto bool, mime *string) {
	t.Helper()
	err := pool.QueryRow(context.Background(),
		`SELECT photo IS NOT NULL, photo_mime FROM employees WHERE id=$1`, id).Scan(&hasPhoto, &mime)
	if err != nil {
		t.Fatal(err)
	}
	return
}

func TestUpdatePhoto_PNG_Saved(t *testing.T) {
	svc, pool, id := setup(t)
	ctx := context.Background()
	data := append(append([]byte{}, pngHeader...), []byte("rest-of-image")...)

	p, err := svc.Update(ctx, id, data)
	if err != nil {
		t.Fatal(err)
	}
	if p.PhotoURL == nil {
		t.Fatal("photoUrl nil")
	}
	got, mime, err := svc.Get(ctx, id)
	if err != nil || mime != "image/png" || !bytes.Equal(got, data) {
		t.Fatalf("load: %v %q", err, mime)
	}
	var oldV, newV string
	_ = pool.QueryRow(ctx, `SELECT old_value::text, new_value::text FROM profile_changes WHERE employee_id=$1 AND field='photo'`, id).Scan(&oldV, &newV)
	if oldV != `{"updated": false}` || newV != `{"updated": true}` {
		t.Fatalf("history %s -> %s", oldV, newV)
	}

	// replacing: old.updated is now true
	if _, err := svc.Update(ctx, id, data); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, `SELECT old_value::text FROM profile_changes WHERE employee_id=$1 AND field='photo' ORDER BY id DESC LIMIT 1`, id).Scan(&oldV)
	if oldV != `{"updated": true}` {
		t.Fatalf("second old %s", oldV)
	}
}

func TestUpdatePhoto_WebP_Accepted(t *testing.T) {
	svc, _, id := setup(t)
	data := []byte("RIFF\x00\x00\x00\x00WEBPVP8 abcd")
	if _, err := svc.Update(context.Background(), id, data); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePhoto_TooLarge(t *testing.T) {
	svc, pool, id := setup(t)
	data := append(append([]byte{}, pngHeader...), make([]byte, service.DefaultMaxPhotoSize+1-len(pngHeader))...)
	_, err := svc.Update(context.Background(), id, data)
	if !errors.Is(err, apperr.ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
	if has, _ := photoState(t, pool, id); has || testutil.CountHistory(t, pool, id) != 0 {
		t.Fatal("db changed")
	}
}

func TestUpdatePhoto_ExactlyMaxSize_OK(t *testing.T) {
	svc, _, id := setup(t)
	data := append(append([]byte{}, pngHeader...), make([]byte, service.DefaultMaxPhotoSize-len(pngHeader))...)
	if _, err := svc.Update(context.Background(), id, data); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePhoto_FakePNG(t *testing.T) {
	svc, pool, id := setup(t)
	_, err := svc.Update(context.Background(), id, []byte("hello"))
	if !errors.Is(err, apperr.ErrUnsupportedType) {
		t.Fatalf("got %v", err)
	}
	if has, _ := photoState(t, pool, id); has || testutil.CountHistory(t, pool, id) != 0 {
		t.Fatal("db changed")
	}
}

func TestUpdatePhoto_UnknownEmployee_NotFound(t *testing.T) {
	svc, _, _ := setup(t)
	_, err := svc.Update(context.Background(), "00000000-0000-0000-0000-000000000000", pngHeader)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

// If saving the photo fails, nothing else from the transaction may remain.
func TestUpdatePhoto_SaveFails_RollsBack(t *testing.T) {
	_, pool, id := setup(t)
	svc := newService(pool, failingStore{repo.NewPGPhotoStore(pool)})

	if _, err := svc.Update(context.Background(), id, pngHeader); err == nil {
		t.Fatal("want error from failing store")
	}
	if n := testutil.CountHistory(t, pool, id); n != 0 {
		t.Fatalf("history rows = %d, want 0", n)
	}
	if has, _ := photoState(t, pool, id); has {
		t.Fatal("photo should still be NULL")
	}
}
