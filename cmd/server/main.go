package main

import (
    "context"
    "log"

    "github.com/gofiber/fiber/v2"

    "media-editor/go-fiber-api/internal/jobs"
    "media-editor/go-fiber-api/internal/routes"
    "media-editor/go-fiber-api/internal/service"
    "media-editor/go-fiber-api/internal/storage/local"
    pg "media-editor/go-fiber-api/internal/storage/postgres"
    "media-editor/go-fiber-api/internal/util"
)

func main() {
    cfg := util.LoadConfig()

    app := fiber.New()

    app.Get("/health", func(c *fiber.Ctx) error {
        return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
    })

    storage, err := local.NewLocalStorage(cfg.StorageDir)
    if err != nil {
        log.Fatalf("failed to init storage: %v", err)
    }
    svc := service.NewImageService()
    pub := jobs.NoopPublisher{}

    repo, err := pg.New(context.Background(), cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
    if err != nil {
        log.Fatalf("failed to init postgres: %v", err)
    }

    routes.Register(app, storage, svc, pub, repo)

    if err := app.Listen(":" + cfg.Port); err != nil {
        log.Fatalf("failed to start server: %v", err)
    }
}
