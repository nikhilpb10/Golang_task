package handlers

import (
	"trades/business"
	"trades/models"

	"github.com/gofiber/fiber/v2"
)

type NetPositionHandler struct {
	business.INetPositionService
}

type INetPositionHandler interface {
	HandleTrade(c *fiber.Ctx) error
}

func NewNetPositionHandler(service business.INetPositionService) *NetPositionHandler {
	return &NetPositionHandler{service}
}

func (controller *NetPositionHandler) HandleTrade(c *fiber.Ctx) error {
	trade := new(models.Trade)
	if err := c.BodyParser(trade); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	updatedPosition, err := controller.GetNetPosition(trade)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(updatedPosition)
}
