package handlers

import (
	"payment/business"
	"payment/constants"
	"payment/models"

	"github.com/gofiber/fiber/v2"
)

type PaymentHandler struct {
	business.IPaymentService
}

type IPaymentHandler interface {
	HandleCreatePayment(c *fiber.Ctx) error
}

func NewPaymentHandler(ipaymenService business.IPaymentService) IPaymentHandler {
	return &PaymentHandler{ipaymenService}
}

func (controller *PaymentHandler) HandleCreatePayment(c *fiber.Ctx) error {
	var paymentRequest models.Payments
	if err := c.BodyParser(&paymentRequest); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constants.BadRequest)
	}

	if err := paymentRequest.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	payment, err := controller.CreatePayment(&paymentRequest)
	if err != nil {
		return err
	}
	return c.JSON(payment)
}
