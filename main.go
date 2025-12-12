// main.go
package main

import (
	"catalog-api/handlers"
	"catalog-api/store"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	store := store.NewCatalogStore()

	authHandler := handlers.NewAuthHandler(store)
	materialHandler := handlers.NewMaterialHandler(store)
	healthHandler := handlers.NewHealthHandler()

	app := fiber.New()
	app.Use(cors.New())
	app.Use(logger.New())

	// Auth
	app.Post("/api/register", authHandler.Register)
	app.Post("/api/login", authHandler.Login)

	// Materials
	app.Get("/api/wishes", materialHandler.GetAll) // GetAllMaterials
	app.Get("/api/wishes/:id", materialHandler.GetByID)
	app.Post("/api/wishes", materialHandler.Create)
	app.Put("/api/wishes/:id", materialHandler.Update)
	app.Delete("/api/wishes/:id", materialHandler.Delete)
	app.Get("/api/wishes/search", materialHandler.Search)
	app.Get("/api/wishes/filter", materialHandler.Filter)
	app.Get("/api/report", materialHandler.Statistics)

	// Health
	app.Get("/api/health", healthHandler.Check)

	// Root
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Catalog API is running!",
			"routes":  "/api/wishes, /api/register, /api/login, /api/health",
		})
	})

	app.Listen(":8080")
}
