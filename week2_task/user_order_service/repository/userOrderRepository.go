package repository

import (
	"userorders/models"

	"gorm.io/gorm"
)

type IOrderRepository interface {
	CreateOrder(order *models.UserOrders) error
	UpdateOrderStatus(orderID, status string) error
}

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) IOrderRepository {
	return &OrderRepository{db: db}
}

func (repo *OrderRepository) CreateOrder(order *models.UserOrders) error {
	return repo.db.Create(order).Error
}

func (repo *OrderRepository) UpdateOrderStatus(orderID, status string) error {
	result := repo.db.Model(&models.UserOrders{}).Where("order_id = ?", orderID).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
