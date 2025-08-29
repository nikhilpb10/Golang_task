package repositories

import (
	"encoding/json"
	"order/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type IOrderRepository interface {
	CreateOrder(order *models.Orders) error
	UpsertOrder(order *models.Orders) error
	UpdateOrderStatus(orderID string, status string) error
	AppendOrderEvent(orderID, event string, meta map[string]any) error
	GetOrderWithEvents(orderID string) (*models.Orders, []models.Order_Event, error)
	ListOrders(status string, limit int) ([]models.Orders, error)
}

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) IOrderRepository {
	return &OrderRepository{db: db}
}

func (repo *OrderRepository) CreateOrder(order *models.Orders) error {
	return repo.db.Create(order).Error
}

func (repo *OrderRepository) UpdateOrderStatus(orderID string, status string) error {
	return repo.db.Model(&models.Orders{}).Where("order_id = ?", orderID).Updates(map[string]any{"status": status, "updated_at": time.Now()}).Error
}

func (r *OrderRepository) AppendOrderEvent(orderID, event string, meta map[string]any) error {
	newevent := models.Order_Event{
		OrderID:   orderID,
		Event:     event,
		Timestamp: time.Now(),
	}
	if meta != nil {
		b, _ := json.Marshal(meta)
		newevent.Meta = b
	}
	return r.db.Create(&event).Error
}

func (r *OrderRepository) GetOrderWithEvents(orderID string) (*models.Orders, []models.Order_Event, error) {
	var order models.Orders
	var events []models.Order_Event
	if err := r.db.First(&order, "order_id = ?", orderID).Error; err != nil {
		return nil, nil, err
	}
	if err := r.db.Where("order_id = ?", orderID).Order("timestamp ASC").Find(&events).Error; err != nil {
		return nil, nil, err
	}
	return &order, events, nil
}

func (r *OrderRepository) ListOrders(status string, limit int) ([]models.Orders, error) {
	var orders []models.Orders
	query := r.db
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("updated_at DESC").Limit(limit).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (repo *OrderRepository) UpsertOrder(order *models.Orders) error {
	return repo.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "order_id"}},
		DoNothing: true,
	}).Create(order).Error
}
