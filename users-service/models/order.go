package models

type Order struct {
	CommonModel
	UserID   uint    `json:"user_id"`
	Amount   float32 `json:"amount"`
	ItemName string  `json:"item_name"`
}
