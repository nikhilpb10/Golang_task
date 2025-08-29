package router

import (
	"userorders/business"
	"userorders/constants"
	"userorders/handlers"
	"userorders/kafka"
	"userorders/repository"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB, producerCh chan []byte, consumer *kafka.Consumer) {
	orderRepo := repository.NewOrderRepository(db)
	service := business.NewOrderService(orderRepo, producerCh)

	handler := handlers.NewOrderHandler(service)
	app.Get(constants.HealthCheck, func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})
	app.Post(constants.CreateOrders, handler.HandleCreateOrder)

	if consumer != nil {
		paymentEvents := handlers.NewPaymentEventHandler(service)
		go consumer.ConsumeRecords(paymentEvents.HandleMessage)
	}
}
