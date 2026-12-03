package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/poonyawat0511/employee-portal/backend/internal/auth"
	"github.com/poonyawat0511/employee-portal/backend/internal/config"
	"github.com/poonyawat0511/employee-portal/backend/internal/db"
	"github.com/poonyawat0511/employee-portal/backend/internal/httpx"
	"github.com/poonyawat0511/employee-portal/backend/internal/profile"
	"github.com/poonyawat0511/employee-portal/backend/internal/skill"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	skillNames, err := skill.LoadFile(cfg.SkillsFile)
	if err != nil {
		log.Fatalf("skills config: %v", err)
	}
	if err := skill.Sync(context.Background(), pool, skillNames); err != nil {
		log.Fatalf("skills sync: %v", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: httpx.ErrorHandler,
		// Photo limit plus 1 MB headroom for multipart overhead, so a photo of
		// exactly MaxPhotoSize reaches the service's own size check.
		BodyLimit: profile.MaxPhotoSize + 1<<20,
	})
	app.Use(logger.New(), recover.New(), cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigin,
		AllowCredentials: true,
	}))

	api := app.Group("/api")
	api.Get("/health", func(c *fiber.Ctx) error {
		if err := pool.Ping(c.Context()); err != nil {
			return httpx.Error(c, fiber.StatusServiceUnavailable, "unavailable", "database unreachable")
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})

	authH := auth.NewHandler(pool, cfg)
	api.Post("/auth/login", authH.Login)
	api.Post("/auth/logout", authH.Logout)

	// Protected routes
	protected := api.Group("", auth.Middleware(cfg.JWTSecret))
	profileH := profile.NewHandler(profile.Deps{
		Service:     profile.NewService(profile.NewRepository(pool), profile.NewPGPhotoStore(pool)),
		HistoryDays: cfg.HistoryDays,
	})
	protected.Get("/me", profileH.Get)
	protected.Put("/me/contact/:field", profileH.UpdateContact)
	protected.Put("/me/photo", profileH.UpdatePhoto)
	protected.Get("/employees/:id/photo", profileH.GetPhoto)
	protected.Get("/me/history", profileH.History)
	skillH := skill.NewHandler(skill.NewService(skill.NewRepository(pool), pool))
	protected.Get("/skills", skillH.List)
	protected.Put("/me/skills", skillH.Set)

	log.Fatal(app.Listen(":" + cfg.Port))
}
