package models

type Scheme struct {
	SchemeCode string `gorm:"primaryKey" json:"scheme_code"`
	SchemeName string `json:"scheme_name"`
}
