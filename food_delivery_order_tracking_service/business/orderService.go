package business

import (
	"order/models"
	"order/repositories"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type IOrderService interface {
	CreateOrder(order *models.Orders) (string, error)
	GetOrderWithEvents(orderID string) (*models.Orders, []models.Order_Event, error)
	ListOrders(status string, limit int) ([]models.Orders, error)
}
type OrderService struct {
	repo repositories.IOrderRepository
}

func NewOrderService(repo repositories.IOrderRepository) IOrderService {
	return &OrderService{repo: repo}
}
func (service *OrderService) CreateOrder(order *models.Orders) (string, error) {
	order.OrderID = "ORD-" + uuid.NewString()
	order.Status = "PLACED"
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	if err := service.repo.CreateOrder(order); err != nil {
		return "", err
	}
	service.repo.AppendOrderEvent(order.OrderID, "CREATED", nil)
	service.repo.AppendOrderEvent(order.OrderID, "PLACED", nil)
	service.StartStatusPipeline(order.OrderID)
	return order.OrderID, nil
}
func (service *OrderService) GetOrderWithEvents(orderID string) (*models.Orders, []models.Order_Event, error) {
	return service.repo.GetOrderWithEvents(orderID)
}
func (service *OrderService) ListOrders(status string, limit int) ([]models.Orders, error) {
	return service.repo.ListOrders(status, limit)
}

var orderStatus = []string{
	"PREPARING",
	"COOKING",
	"OUT_FOR_DELIVERY",
	"DELIVERED",
}

func (service *OrderService) StartStatusPipeline(orderID string) {
	go func() {
		for _, status := range orderStatus {
			time.Sleep(5 * time.Second)
			err := service.repo.UpdateOrderStatus(orderID, status)
			if err != nil {
				log.Error().Err(err).Str("order_id", orderID).Msg("status update failed")
				return
			}
			service.repo.AppendOrderEvent(orderID, status, nil)
		}
	}()
}
