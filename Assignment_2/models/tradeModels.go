package models

import "errors"

type Trade struct {
	Symbol   string  `json:"symbol"`
	Action   string  `json:"action"`
	Quantity uint    `json:"quantity"`
	Price    float64 `json:"price"`
}

type NetPosition struct {
	Id            uint    `json:"id" gorm:"primaryKey;autoIncrement"`
	Symbol        string  `json:"symbol" gorm:"uniqueIndex`
	Quantity      uint    `json:"quantity"`
	NetInvestment float64 `json:"netinvestment"`
	LastModified  int64   `json:"last_modified" gorm:"index"`
}

func (t *Trade) Validate() error {
	if t.Symbol == "" {
		return errors.New("symbol is required")
	}
	if t.Action != "BUY" && t.Action != "SELL" {
		return errors.New("action must be BUY or SELL")
	}
	if t.Quantity == 0 {
		return errors.New("quantity is required")
	}
	if t.Price == 0 {
		return errors.New("price is required")
	}
	return nil
}
