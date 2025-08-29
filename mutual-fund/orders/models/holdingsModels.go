package models

type Holding struct {
	UserID     string  `gorm:"primaryKey" json:"user_id"`
	SchemeCode string  `gorm:"primaryKey" json:"scheme_code"`
	Units      float64 `json:"units"`
}
