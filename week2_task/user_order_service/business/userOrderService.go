package business

import (
	"fmt"
	"time"
	"userorders/models"
	"userorders/repository"

	"github.com/google/uuid"
)

type IOrderService interface {
	CreateOrder(order *models.UserOrders) (string, error)
	UpdatePaymentStatus(orderID, status string) error
}
type OrderService struct {
	repo       repository.IOrderRepository
	producerCh chan []byte
}

func NewOrderService(repo repository.IOrderRepository, producerCh chan []byte) IOrderService {
	return &OrderService{repo: repo, producerCh: producerCh}
}

func (service *OrderService) CreateOrder(order *models.UserOrders) (string, error) {
	order.OrderID = "ORD-" + uuid.NewString()
	order.Status = "PLACED"
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	if err := service.repo.CreateOrder(order); err != nil {
		return "", err
	}

	if service.producerCh != nil {
		service.producerCh <- order.ToBytes()
	}

	return order.OrderID, nil
}

func (service *OrderService) UpdatePaymentStatus(orderID, status string) error {
	if orderID == "" {
		return fmt.Errorf("invalid orderID")
	}
	return service.repo.UpdateOrderStatus(orderID, status)
}
