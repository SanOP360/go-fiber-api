package routes

import (
    "context"
    "net/http"

    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/gofiber/fiber/v2/middleware/logger"
    "github.com/gofiber/fiber/v2/middleware/recover"

    "media-editor/go-fiber-api/internal/jobs"
    "media-editor/go-fiber-api/internal/service"
    "media-editor/go-fiber-api/internal/storage/local"
    pg "media-editor/go-fiber-api/internal/storage/postgres"
)

type Handlers struct {
    storage *local.LocalStorage
    svc     *service.ImageService
    pub     jobs.Publisher
    repo    *pg.Repo
}

func Register(app *fiber.App, storage *local.LocalStorage, svc *service.ImageService, pub jobs.Publisher, repo *pg.Repo) {
    app.Use(logger.New())
    app.Use(recover.New())
    app.Use(cors.New())

    h := &Handlers{storage: storage, svc: svc, pub: pub, repo: repo}

    api := app.Group("/api/v1")
    api.Post("/images", h.uploadImage)
    api.Post("/images/:id/process", h.processImage)
    api.Get("/images/:id/status", h.getStatus)
}

func (h *Handlers) uploadImage(c *fiber.Ctx) error {
    fileHeader, err := c.FormFile("file")
    if err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "file is required"})
    }
    file, err := fileHeader.Open()
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to open file"})
    }
    defer file.Close()

    id, _, err := h.storage.Save(file, fileHeader.Filename)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save file"})
    }

    h.svc.SetStatus(id, service.StatusUploaded)
    _ = h.repo.UpsertStatus(c.Context(), id, string(service.StatusUploaded))
    return c.Status(http.StatusCreated).JSON(fiber.Map{"id": id, "status": service.StatusUploaded})
}

type processBody struct {
    Operations map[string]any `json:"operations"`
}

func (h *Handlers) processImage(c *fiber.Ctx) error {
    id := c.Params("id")
    var body processBody
    if len(c.Body()) > 0 {
        if err := c.BodyParser(&body); err != nil {
            return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON"})
        }
    }

    h.svc.SetStatus(id, service.StatusProcessing)
    _ = h.repo.UpsertStatus(c.Context(), id, string(service.StatusProcessing))
    _ = h.pub.PublishProcess(context.Background(), id, body.Operations)

    return c.Status(http.StatusAccepted).JSON(fiber.Map{"id": id, "status": service.StatusProcessing})
}

func (h *Handlers) getStatus(c *fiber.Ctx) error {
    id := c.Params("id")
    if st, ok := h.svc.GetStatus(id); ok {
        return c.JSON(fiber.Map{"id": id, "status": st})
    }
    if status, ok, err := h.repo.GetStatus(c.Context(), id); err == nil && ok {
        return c.JSON(fiber.Map{"id": id, "status": status})
    }
    return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
}


