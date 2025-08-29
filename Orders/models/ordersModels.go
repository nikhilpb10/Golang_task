package models

type OrdersRequest struct {
	Id         uint    `json:"id"`
	UserID     uint    `json:"userId" gorm:"foriegnkey"`
	Status     string  `json:"status"`
	Toatlcents float64 `json:"total_cents"`
}
