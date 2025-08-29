package router

import (
	"orders/business"
	"orders/handlers"
	"orders/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetRouter(db *gorm.DB) *fiber.App {
	userRepo := repositories.NewUserRepository(db)
	userService := business.NewUserService(userRepo)
	userHandler := handlers.NewRegistrationController(userService)

	app := fiber.New()

	userGroup := app.Group("/api/v1/user")
	userGroup.Post("/", userHandler.HandleCreateUser)
	userGroup.Get("/:email", userHandler.HandleGetUserByEmail)

	return app
}
