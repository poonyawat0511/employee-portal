// Package routes builds every module and mounts its routes under /api.
package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/poonyawat0511/employee-portal/backend/config"
	"github.com/poonyawat0511/employee-portal/backend/middleware"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"

	authcontroller "github.com/poonyawat0511/employee-portal/backend/modules/auth/controller"
	authrepo "github.com/poonyawat0511/employee-portal/backend/modules/auth/repo"
	authroutes "github.com/poonyawat0511/employee-portal/backend/modules/auth/routes"
	authservice "github.com/poonyawat0511/employee-portal/backend/modules/auth/service"

	employeecontroller "github.com/poonyawat0511/employee-portal/backend/modules/employee/controller"
	employeerepo "github.com/poonyawat0511/employee-portal/backend/modules/employee/repo"
	employeeroutes "github.com/poonyawat0511/employee-portal/backend/modules/employee/routes"
	employeeservice "github.com/poonyawat0511/employee-portal/backend/modules/employee/service"

	historycontroller "github.com/poonyawat0511/employee-portal/backend/modules/history/controller"
	historyrepo "github.com/poonyawat0511/employee-portal/backend/modules/history/repo"
	historyroutes "github.com/poonyawat0511/employee-portal/backend/modules/history/routes"
	historyservice "github.com/poonyawat0511/employee-portal/backend/modules/history/service"

	photocontroller "github.com/poonyawat0511/employee-portal/backend/modules/photo/controller"
	photorepo "github.com/poonyawat0511/employee-portal/backend/modules/photo/repo"
	photoroutes "github.com/poonyawat0511/employee-portal/backend/modules/photo/routes"
	photoservice "github.com/poonyawat0511/employee-portal/backend/modules/photo/service"

	skillcontroller "github.com/poonyawat0511/employee-portal/backend/modules/skill/controller"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	skillroutes "github.com/poonyawat0511/employee-portal/backend/modules/skill/routes"
	skillservice "github.com/poonyawat0511/employee-portal/backend/modules/skill/service"
)

// Setup wires repositories -> services -> controllers and registers all routes.
func Setup(app *fiber.App, pool *pgxpool.Pool, cfg config.Config) {
	// Repositories (shared: several services write history in their own transaction).
	employees := employeerepo.NewEmployeeRepo(pool)
	skills := skillrepo.NewSkillRepo(pool)
	history := historyrepo.NewHistoryRepo(pool)
	photos := photorepo.NewPGPhotoStore(pool)

	// Services
	employeeSvc := employeeservice.NewEmployeeService(pool, employees, skills, history)
	skillSvc := skillservice.NewSkillService(pool, skills, employees, history)
	photoSvc := photoservice.NewPhotoService(pool, photos, employees, employeeSvc, history, cfg.MaxPhotoBytes)
	historySvc := historyservice.NewHistoryService(history)
	authSvc := authservice.NewAuthService(authrepo.NewAuthRepo(pool), cfg.JWTSecret)

	api := app.Group("/api")

	// Public routes: registered before the protected group.
	api.Get("/health", func(c *fiber.Ctx) error {
		if err := pool.Ping(c.Context()); err != nil {
			return httpx.Error(c, fiber.StatusServiceUnavailable, "unavailable", "database unreachable")
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})
	authroutes.Register(api, authcontroller.NewAuthController(authSvc, cfg.CookieSecure))

	// Protected routes: one group with the auth middleware, shared by every module.
	protected := api.Group("", middleware.Auth(cfg.JWTSecret))
	employeeroutes.Register(protected, employeecontroller.NewEmployeeController(employeeSvc))
	photoroutes.Register(protected, photocontroller.NewPhotoController(photoSvc))
	skillroutes.Register(protected, skillcontroller.NewSkillController(skillSvc))
	historyroutes.Register(protected, historycontroller.NewHistoryController(historySvc, cfg.HistoryDays))
}
