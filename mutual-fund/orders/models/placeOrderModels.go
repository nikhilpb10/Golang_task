package models

import (
	"errors"
	"time"
)

type PlaceOrderRequest struct {
	UserID     string  `json:"user_id"`
	SchemeCode string  `json:"scheme_code"`
	Side       string  `json:"side"`
	Amount     float64 `json:"amount"`
}

type PlaceOrderResponse struct {
	UserID  string `json:"user_id"`
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

type Order struct {
	ID          string     `gorm:"primaryKey" json:"id"`
	UserID      string     `json:"user_id"`
	SchemeCode  string     `json:"scheme_code"`
	Side        string     `json:"side"`
	Amount      float64    `json:"amount"`
	Nav_Used    float64    `json:"nav_used"`
	Units       float64    `json:"units"`
	Status      string     `json:"status"`
	PlacedAt    time.Time  `json:"placed_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	ContractURL string     `json:"contract_url"`
}

func (req *PlaceOrderRequest) Validate() error {
	if req.UserID == "" {
		return errors.New("user_id is required")
	}
	if req.SchemeCode == "" {
		return errors.New("scheme_code is required")
	}
	if req.Side != "BUY" && req.Side != "SELL" {
		return errors.New("side must be BUY or SELL")
	}
	if req.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}
