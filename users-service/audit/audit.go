package audit

import (
	"encoding/json"
	"log"
	"time"
	"users-service/database"
	"users-service/models"
)

type auditMessage struct {
	User   *models.User
	Action string
}

var auditChan = make(chan auditMessage, 100)

func StartAuditWorker(db database.IUserDB) {
	go func() {
		for msg := range auditChan {
			details, err := json.Marshal(msg.User)
			if err != nil {
				log.Printf("Failed to marshal user snapshot: %v", err)
				continue
			}

			logEntry := models.AuditLog{
				UserID:    msg.User.Id,
				Action:    msg.Action,
				Timestamp: time.Now().Unix(),
				Details:   string(details),
			}

			if err := db.InsertAuditLog(&logEntry); err != nil {
				log.Printf("Failed to insert audit log: %v", err)
			}
		}
	}()
}

func LogAction(user *models.User, action string) {
	auditChan <- auditMessage{
		User:   user,
		Action: action,
	}
}
