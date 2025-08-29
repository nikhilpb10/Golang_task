package models

import (
	"order/constants"
	"strings"
	"time"

	"gorm.io/datatypes"
)

type Orders struct {
	OrderID      string        `json:"order_id" gorm:"primaryKey"`
	CustomerName string        `json:"customer_name"`
	Address      string        `json:"address"`
	Item         string        `json:"item"`
	Size         string        `json:"size"`
	Status       string        `json:"status"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	Events       []Order_Event `json:"events,omitempty" gorm:"foreignKey:OrderID"`
}

type Order_Event struct {
	ID        uint64         `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID   string         `json:"order_id" gorm:"index"`
	Event     string         `json:"event"`
	Timestamp time.Time      `json:"timestamp"`
	Meta      datatypes.JSON `json:"meta,omitempty"`
}

func (request *Orders) Validate() error {
	if strings.TrimSpace(request.CustomerName) == "" {
		return constants.ErrInvalidCustomerName
	}
	if strings.TrimSpace(request.Address) == "" {
		return constants.ErrInvalidAddress
	}
	if strings.TrimSpace(request.Item) == "" {
		return constants.ErrInvalidItem
	}

	// validSizes := map[string]bool{
	// 	"small":  true,
	// 	"medium": true,
	// 	"large":  true,
	// }
	// if !validSizes[strings.ToLower(request.Size)] {
	// 	return constants.ErrInvalidSize
	// }

	if request.Size != "small" && request.Size != "medium" && request.Size != "large" {
		return constants.ErrInvalidSize
	}

	return nil
}
