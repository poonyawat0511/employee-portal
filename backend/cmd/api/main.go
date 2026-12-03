package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/poonyawat0511/employee-portal/backend/config"
	photoservice "github.com/poonyawat0511/employee-portal/backend/modules/photo/service"
	skillrepo "github.com/poonyawat0511/employee-portal/backend/modules/skill/repo"
	skillservice "github.com/poonyawat0511/employee-portal/backend/modules/skill/service"
	"github.com/poonyawat0511/employee-portal/backend/pkg/httpx"
	"github.com/poonyawat0511/employee-portal/backend/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := config.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := config.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	// Make the skills table match config/skills.yaml on every start.
	skillNames, err := skillservice.LoadFile(cfg.SkillsFile)
	if err != nil {
		log.Fatalf("skills config: %v", err)
	}
	if err := skillrepo.NewSkillRepo(pool).Sync(context.Background(), skillNames); err != nil {
		log.Fatalf("skills sync: %v", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: httpx.ErrorHandler,
		// Photo limit plus 1 MB headroom for multipart overhead, so a photo of
		// exactly MaxPhotoSize reaches the service's own size check.
		BodyLimit: photoservice.MaxPhotoSize + 1<<20,
	})
	app.Use(logger.New(), recover.New(), cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigin,
		AllowCredentials: true,
	}))

	routes.Setup(app, pool, cfg)

	log.Fatal(app.Listen(":" + cfg.Port))
}
