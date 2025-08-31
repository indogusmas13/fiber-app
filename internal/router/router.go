package router

import (
	"github.com/gofiber/fiber/v2"
	"fiber-app/internal/user"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/users", user.GetUsersHandler)
	api.Post("/users", user.CreateUserHandler)
}
