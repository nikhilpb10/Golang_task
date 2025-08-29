package router

import (
	"payment/business"
	"payment/constants"
	"payment/handlers"
	"payment/kafka"
	"payment/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB, producerCh chan []byte, consumer *kafka.Consumer) {
	paymentDb := repositories.NewPaymentDB(db)
	service := business.NewPaymentService(paymentDb, producerCh)

	paymentHandler := handlers.NewPaymentHandler(service)
	orderEventHandler := handlers.NewOrderEventHandler(service)

	app.Get(constants.HealthCheck, func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})
	app.Post(constants.Createpayment, paymentHandler.HandleCreatePayment)

	if consumer != nil {
		go consumer.ConsumeRecords(orderEventHandler.HandleMessage)
	}
}
