package router

import (
	"order/business"
	"order/constants"
	"order/handlers"
	"order/kafka"
	"order/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB, pub kafka.Publisher) {
	service := business.NewOrderService(repositories.NewOrderRepository(db))
	handler := handlers.NewOrderHandler(service, pub)

	app.Get(constants.HealthCheck, func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})
	app.Post(constants.CreateOrders, handler.HandleCreateOrder)
	app.Get(constants.GetOrderID, handler.HandleGetOrderByID)
	app.Get(constants.OrderList, handler.HandleListOrders)
}
