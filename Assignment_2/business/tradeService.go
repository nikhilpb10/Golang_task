package business

import (
	"errors"
	"time"
	"trades/constants"
	"trades/models"
	"trades/repositories"
)

type NetPositionService struct {
	repositories.INetPositionDB
}

type INetPositionService interface {
	GetNetPosition(trade *models.Trade) (*models.NetPosition, error)
}

func NewNetPositionService(repo repositories.INetPositionDB) INetPositionService {
	return &NetPositionService{repo}
}

func (service *NetPositionService) GetNetPosition(trade *models.Trade) (*models.NetPosition, error) {
	position, err := service.GetBySymbol(trade.Symbol)
	if err != nil {
		return nil, err
	}

	if trade.Action == constants.Buy {
		if position == nil {
			position = &models.NetPosition{
				Symbol:        trade.Symbol,
				Quantity:      trade.Quantity,
				NetInvestment: float64(trade.Quantity) * trade.Price,
				LastModified:  time.Now().Unix(),
			}
			return service.Create(position)
		}
		position.Quantity += trade.Quantity
		position.NetInvestment += float64(trade.Quantity) * trade.Price
		position.LastModified = time.Now().Unix()
		return service.Update(position)

	} else if trade.Action == "SELL" {
		if position == nil {
			return nil, errors.New("stock not found in portfolio")
		}

		if trade.Quantity > position.Quantity {
			return nil, errors.New("not enough shares to sell")
		}

		position.Quantity -= trade.Quantity
		position.NetInvestment -= trade.Price * float64(trade.Quantity)
		position.LastModified = time.Now().Unix()

		return service.Update(position)
	}

	return nil, errors.New("invalid trade action")
}
