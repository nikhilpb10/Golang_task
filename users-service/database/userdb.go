package database

import (
	"fmt"
	"users-service/models"

	"gorm.io/gorm"
)

type IUserDB interface {
	Create(user *models.User) (*models.User, error)
	GetBy(id string) (*models.User, error)
	GetByLimit(limit, offset int) ([]models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	DeleteUser(id uint) (string, error)
	InsertAuditLog(log *models.AuditLog) error
}

type UserDb struct {
	DB *gorm.DB
}

func NewUserDB(db *gorm.DB) IUserDB {
	return &UserDb{db}
}

func (udb *UserDb) Create(user *models.User) (*models.User, error) {
	if err := udb.DB.AutoMigrate(&models.User{}); err != nil {
		return nil, err
	}
	tx := udb.DB.Create(user)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return user, nil
}

func (udb *UserDb) GetBy(id string) (*models.User, error) {
	user := new(models.User)
	tx := udb.DB.First(user, id)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return user, nil
}

func (udb *UserDb) GetByLimit(limit, offset int) ([]models.User, error) {
	var users []models.User
	tx := udb.DB.Limit(limit).Offset(offset).Find(&users)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return users, nil
}

func (udb *UserDb) UpdateUser(user *models.User) (*models.User, error) {
	tx := udb.DB.Save(user)
	if tx.Error != nil {
		fmt.Print(tx.Error)
		return nil, tx.Error
	}
	return user, nil
}

func (udb *UserDb) DeleteUser(id uint) (string, error) {
	user := models.User{}
	tx := udb.DB.Delete(&user, id)
	if tx.Error != nil {
		return "", tx.Error
	}
	return "user deleted", nil
}

func (udb *UserDb) InsertAuditLog(log *models.AuditLog) error {
	if err := udb.DB.AutoMigrate(&models.AuditLog{}); err != nil {
		return err
	}
	return udb.DB.Create(log).Error
}
