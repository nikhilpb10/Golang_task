package models

import (
	"encoding/json"
	"errors"
	"time"
)

type Payments struct {
	PatmentId     uint      `json:"payment_id" gorm:"autoIncrement;primaryKey"`
	PaymentAmount float64   `json:"paymentAmount" `
	PaymentStatus string    `json:"paymentStatus"`
	Created_at    time.Time `json:"created_at" gorm:"autoCreateTime"`
	Updated_at    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	Order_id      uint      `json:"order_id"`
}

type UserOrders struct {
	ID           int    `json:"id"`
	UserID       int    `json:"user_id"`
	CustomerName string `json:"customer_name"`
	Status       string `json:"status"`
}

func (Payments) TableName() string {
	return "Payments"
}

func (p *Payments) Validate() error {
	if p.Order_id == 0 {
		return errors.New("invalid order id")
	}
	if p.PaymentAmount <= 0 {
		return errors.New("invalid payment amount")
	}
	return nil
}

func (p *Payments) ToBytes() []byte {
	bytes, _ := json.Marshal(p)
	return bytes
}
