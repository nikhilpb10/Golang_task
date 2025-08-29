package handlers

import (
	"encoding/json"
	"payment/business"
	"payment/models"

	"github.com/rs/zerolog/log"
)

type OrderEventHandler struct {
	business.IPaymentService
}

func NewOrderEventHandler(service business.IPaymentService) *OrderEventHandler {
	return &OrderEventHandler{service}
}

func (handler *OrderEventHandler) HandleMessage(message []byte) {
	var order models.UserOrders
	if err := json.Unmarshal(message, &order); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal user order message")
		return
	}

	if order.ID == 0 || order.Amount <= 0 {
		log.Error().Interface("order", order).Msg("invalid order data received")
		return
	}

	payment := &models.Payments{
		Order_id:      uint(order.ID),
		PaymentAmount: order.Amount,
	}

	if _, err := handler.CreatePayment(payment); err != nil {
		log.Error().Err(err).Msg("failed to create payment from order event")
		return
	}

	log.Info().
		Uint("order_id", uint(order.ID)).
		Str("status", payment.PaymentStatus).
		Msg("payment processed for received order")
}
