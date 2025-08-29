package models

type AuditLog struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	UserID    uint   `json:"user_id"`
	Action    string `json:"action"`
	Timestamp int64  `json:"timestamp"`
	Details   string `json:"details"`
}
