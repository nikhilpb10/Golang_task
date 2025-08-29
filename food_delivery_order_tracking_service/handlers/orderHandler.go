package handlers

import (
	"context"
	"time"

	"order/business"
	"order/constants"
	"order/kafka"
	"order/models"

	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct {
	business.IOrderService
	pub kafka.Publisher
}

type IOrderHandler interface {
	HandleCreateOrder(c *fiber.Ctx) error
	HandleGetOrderByID(c *fiber.Ctx) error
	HandleListOrders(c *fiber.Ctx) error
}

func NewOrderHandler(iuserServicedb business.IOrderService, pub kafka.Publisher) IOrderHandler {
	return &OrderHandler{iuserServicedb, pub}
}

func (controller *OrderHandler) HandleCreateOrder(c *fiber.Ctx) error {
	var orderRequest models.Orders
	if err := c.BodyParser(&orderRequest); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constants.BadRequest)
	}
	if err := orderRequest.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	orderRequest.CreatedAt = time.Now()

	orderID, err := controller.CreateOrder(&orderRequest)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	_ = controller.pub.PublishOrderCreated(context.Background(), map[string]any{
		"order_id":      orderID,
		"customer_name": orderRequest.CustomerName,
		"address":       orderRequest.Address,
		"item":          orderRequest.Item,
		"size":          orderRequest.Size,
		"created_at":    time.Now().UTC().Format(time.RFC3339),
	}, orderID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"order_id": orderID,
	})
}

func (controller *OrderHandler) HandleGetOrderByID(c *fiber.Ctx) error {
	orderID := c.Params("order_id")
	if orderID == "" {
		return fiber.NewError(fiber.StatusBadRequest)
	}
	order, events, err := controller.GetOrderWithEvents(orderID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{
		"order":  order,
		"events": events,
	})
}

func (controller *OrderHandler) HandleListOrders(c *fiber.Ctx) error {
	status := c.Query("status")
	limit := c.QueryInt("limit", 10)
	orders, err := controller.ListOrders(status, limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(orders)
}
