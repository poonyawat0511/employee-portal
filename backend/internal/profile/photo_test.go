package profile

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/internal/apperr"
)

var pngHeader = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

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

	p, err := svc.UpdatePhoto(ctx, id, data)
	if err != nil {
		t.Fatal(err)
	}
	if p.PhotoURL == nil {
		t.Fatal("photoUrl nil")
	}
	got, mime, err := svc.photos.Load(ctx, id)
	if err != nil || mime != "image/png" || !bytes.Equal(got, data) {
		t.Fatalf("load: %v %q", err, mime)
	}
	var oldV, newV string
	_ = pool.QueryRow(ctx, `SELECT old_value::text, new_value::text FROM profile_changes WHERE employee_id=$1 AND field='photo'`, id).Scan(&oldV, &newV)
	if oldV != `{"updated": false}` || newV != `{"updated": true}` {
		t.Fatalf("history %s -> %s", oldV, newV)
	}

	// replacing: old.updated is now true
	if _, err := svc.UpdatePhoto(ctx, id, data); err != nil {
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
	if _, err := svc.UpdatePhoto(context.Background(), id, data); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePhoto_TooLarge(t *testing.T) {
	svc, pool, id := setup(t)
	data := append(append([]byte{}, pngHeader...), make([]byte, MaxPhotoSize+1-len(pngHeader))...)
	_, err := svc.UpdatePhoto(context.Background(), id, data)
	if !errors.Is(err, apperr.ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
	if has, _ := photoState(t, pool, id); has || countHistory(t, pool, id) != 0 {
		t.Fatal("db changed")
	}
}

func TestUpdatePhoto_ExactlyMaxSize_OK(t *testing.T) {
	svc, _, id := setup(t)
	data := append(append([]byte{}, pngHeader...), make([]byte, MaxPhotoSize-len(pngHeader))...)
	if _, err := svc.UpdatePhoto(context.Background(), id, data); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePhoto_FakePNG(t *testing.T) {
	svc, pool, id := setup(t)
	_, err := svc.UpdatePhoto(context.Background(), id, []byte("hello"))
	if !errors.Is(err, apperr.ErrUnsupportedType) {
		t.Fatalf("got %v", err)
	}
	if has, _ := photoState(t, pool, id); has || countHistory(t, pool, id) != 0 {
		t.Fatal("db changed")
	}
}

func TestUpdatePhoto_UnknownEmployee_NotFound(t *testing.T) {
	svc, _, _ := setup(t)
	_, err := svc.UpdatePhoto(context.Background(), "00000000-0000-0000-0000-000000000000", pngHeader)
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestGetPhoto_NotFound_404(t *testing.T) {
	app, ck := newApp(t)
	req := httptest.NewRequest("GET", "/api/employees/00000000-0000-0000-0000-000000000000/photo", nil)
	req.AddCookie(ck)
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestGetPhoto_BadID_404(t *testing.T) {
	app, ck := newApp(t)
	req := httptest.NewRequest("GET", "/api/employees/not-a-uuid/photo", nil)
	req.AddCookie(ck)
	if resp, _ := app.Test(req); resp.StatusCode != 404 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func upload(t *testing.T, app interface {
	Test(*http.Request, ...int) (*http.Response, error)
}, ck *http.Cookie, data []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("photo", "evil.png") // filename/type must be ignored
	_, _ = fw.Write(data)
	_ = w.Close()
	req := httptest.NewRequest("PUT", "/api/me/photo", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.AddCookie(ck)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestHandler_Photo_UploadAndServe(t *testing.T) {
	app, ck := newApp(t)
	data := append(append([]byte{}, pngHeader...), []byte("xyz")...)
	if r := upload(t, app, ck, data); r.StatusCode != 200 {
		t.Fatalf("upload %d", r.StatusCode)
	}
	// find own id via /api/me
	meReq := httptest.NewRequest("GET", "/api/me", nil)
	meReq.AddCookie(ck)
	me, _ := app.Test(meReq)
	var m struct{ ID string }
	jsonDecode(t, me, &m)

	req := httptest.NewRequest("GET", "/api/employees/"+m.ID+"/photo", nil)
	req.AddCookie(ck)
	resp, _ := app.Test(req)
	body := new(bytes.Buffer)
	_, _ = body.ReadFrom(resp.Body)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" ||
		resp.Header.Get("Cache-Control") != "private, max-age=86400" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(body.Bytes(), data) {
		t.Fatalf("serve %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"))
	}
}

func TestHandler_Photo_ErrorCodes(t *testing.T) {
	app, ck := newApp(t)
	big := append(append([]byte{}, pngHeader...), make([]byte, MaxPhotoSize+1)...)
	if r := upload(t, app, ck, big); r.StatusCode != 413 {
		t.Fatalf("big %d", r.StatusCode)
	}
	if r := upload(t, app, ck, []byte("hello")); r.StatusCode != 415 {
		t.Fatalf("fake %d", r.StatusCode)
	}
	// missing field -> 400
	req := httptest.NewRequest("PUT", "/api/me/photo", nil)
	req.AddCookie(ck)
	if r, _ := app.Test(req); r.StatusCode != 400 {
		t.Fatalf("missing %d", r.StatusCode)
	}
}

// failingStore always fails on Save, after UpdatePhoto has started its transaction.
type failingStore struct{ PhotoStore }

func (failingStore) Save(context.Context, pgx.Tx, string, []byte, string) error {
	return errors.New("disk full")
}

// If saving the photo fails, nothing else from the transaction may remain.
func TestUpdatePhoto_SaveFails_RollsBack(t *testing.T) {
	svc, pool, id := setup(t)
	svc.photos = failingStore{svc.photos}

	if _, err := svc.UpdatePhoto(context.Background(), id, pngHeader); err == nil {
		t.Fatal("want error from failing store")
	}
	if n := countHistory(t, pool, id); n != 0 {
		t.Fatalf("history rows = %d, want 0", n)
	}
	if has, _ := photoState(t, pool, id); has {
		t.Fatal("photo should still be NULL")
	}
}
