package main

import (
	"log"

	"github.com/Luuuuuis/ASWE-Pattern/entity"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// Setup entities
	entityController := setupEntities()

	// Routes
	routes := app.Group("/api")
	routes.Get("/entities", entityController.Get)
	routes.Get("/entities/:id", entityController.GetByID)
	routes.Post("/entities", entityController.Post)
	routes.Put("/entities/:id", entityController.Put)
	routes.Delete("/entities/:id", entityController.Delete)

	// Start server
	log.Fatal(app.Listen(":3000"))
}

func setupEntities() *entity.Controller {
	// Create a new repository
	repo := entity.NewRepository()

	// Create a new service
	service := entity.NewService(repo)

	// Create a new controller
	controller := entity.NewController(service)

	return controller
}
