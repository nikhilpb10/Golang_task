package handlers

import (
	"orders/business"
	"orders/constants"
	"orders/models"

	"github.com/gofiber/fiber/v2"
)

type IPlaceOrderHandler interface {
	HandlePlaceOrder(c *fiber.Ctx) error
}

type PlaceOrderHandler struct {
	service business.IPlaceOrderService
}

func NewPlaceOrderHandler(service business.IPlaceOrderService) IPlaceOrderHandler {
	return &PlaceOrderHandler{service: service}
}

func (controller *PlaceOrderHandler) HandlePlaceOrder(c *fiber.Ctx) error {
	var orderRequest models.PlaceOrderRequest
	if err := c.BodyParser(&orderRequest); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constants.BadRequest)
	}

	if err := orderRequest.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	response, err := controller.service.PlaceOrder(&orderRequest)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}
