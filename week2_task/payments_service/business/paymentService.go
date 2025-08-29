package business

import (
	"payment/models"
	"payment/repositories"
)

type IPaymentService interface {
	CreatePayment(payment *models.Payments) (*models.Payments, error)
}
type PaymentService struct {
	repo       repositories.IPaymentDB
	producerCh chan []byte
}

func NewPaymentService(repo repositories.IPaymentDB, producerCh chan []byte) IPaymentService {
	return &PaymentService{repo: repo, producerCh: producerCh}
}

func (service *PaymentService) CreatePayment(payment *models.Payments) (*models.Payments, error) {
	if int(payment.PaymentAmount)%2 == 0 {
		payment.PaymentStatus = "Success"
	} else {
		payment.PaymentStatus = "Failure"
	}

	payments, err := service.repo.CreatePayment(payment)
	if err != nil {
		return nil, err
	}

	if service.producerCh != nil {
		service.producerCh <- payments.ToBytes()
	}

	return payments, nil
}
