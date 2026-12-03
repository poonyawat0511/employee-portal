package controller_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/controller"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/routes"
	"github.com/poonyawat0511/employee-portal/backend/modules/skill/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/testutil"
)

func TestHandler_Set_RequiresSkillIDs(t *testing.T) {
	pool := testutil.NewDB(t)
	svc := service.NewSkillService(pool, repo.NewSkillRepo(pool), employeerepo.NewEmployeeRepo(pool), historyrepo.NewHistoryRepo(pool))
	app, api, ck := testutil.AuthedApp(t, testutil.EmployeeID(t, pool, "EMP001"))
	routes.Register(api, controller.NewSkillController(svc))
	put := func(body string) int {
		req := httptest.NewRequest("PUT", "/api/me/skills", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(ck)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}
	for _, b := range []string{`{}`, `{"skillIds":null}`} {
		if s := put(b); s != 400 {
			t.Fatalf("%s -> %d, want 400", b, s)
		}
	}
	if s := put(`{"skillIds":[]}`); s != 200 {
		t.Fatalf("empty array -> %d, want 200", s)
	}
}
