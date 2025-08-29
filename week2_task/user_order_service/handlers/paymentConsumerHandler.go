package handlers

import (
	"encoding/json"
	"userorders/business"
	"userorders/models"

	"github.com/rs/zerolog/log"
)

type PaymentEventHandler struct {
	business.IOrderService
}

func NewPaymentEventHandler(paymentConsume business.IOrderService) *PaymentEventHandler {
	return &PaymentEventHandler{paymentConsume}
}

func (controller *PaymentEventHandler) HandleMessage(message []byte) {
	var evt models.PaymentResponse
	if err := json.Unmarshal(message, &evt); err != nil {
		log.Error().Err(err).Msg("failed to unmarshal payment response")
		return
	}
	if evt.OrderID == "" || evt.PaymentStatus == "" {
		log.Error().Interface("event", evt).Msg("invalid payment event")
		return
	}

	if err := controller.UpdatePaymentStatus(evt.OrderID, evt.PaymentStatus); err != nil {
		log.Error().Err(err).Str("order_id", evt.OrderID).Msg("failed to update order status")
		return
	}

	log.Info().
		Str("order_id", evt.OrderID).
		Str("status", evt.PaymentStatus).
		Msg("order status updated from payment event")
}
