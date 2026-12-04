package controller_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	employeecontroller "github.com/poonyawat0511/employee-portal/backend/modules/employee/controller"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	employeeroutes "github.com/poonyawat0511/employee-portal/backend/modules/employee/routes"
	employeeservice "github.com/poonyawat0511/employee-portal/backend/modules/employee/service"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/controller"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/routes"
	"github.com/poonyawat0511/employee-portal/backend/modules/photo/service"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

var pngHeader = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// newApp mounts the photo routes plus GET /api/me (used to look up the own id).
func newApp(t *testing.T) (*fiber.App, *http.Cookie) {
	pool := testutil.NewDB(t)
	employees := employeerepo.NewEmployeeRepo(pool)
	history := historyrepo.NewHistoryRepo(pool)
	profiles := employeeservice.NewEmployeeService(pool, employees, skillrepo.NewSkillRepo(pool), history)
	svc := service.NewPhotoService(pool, repo.NewPGPhotoStore(pool), employees, profiles, history, service.DefaultMaxPhotoSize)

	app, api, ck := testutil.AuthedApp(t, testutil.EmployeeID(t, pool, "EMP001"))
	routes.Register(api, controller.NewPhotoController(svc))
	employeeroutes.Register(api, employeecontroller.NewEmployeeController(profiles))
	return app, ck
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
	testutil.DecodeJSON(t, me, &m)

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
	big := append(append([]byte{}, pngHeader...), make([]byte, service.DefaultMaxPhotoSize+1)...)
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
