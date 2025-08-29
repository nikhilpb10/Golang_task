package repositories

import (
	"trades/models"

	"gorm.io/gorm"
)

type INetPositionDB interface {
	GetBySymbol(symbol string) (*models.NetPosition, error)
	Create(position *models.NetPosition) (*models.NetPosition, error)
	Update(position *models.NetPosition) (*models.NetPosition, error)
}

type NetPositionDB struct {
	DB *gorm.DB
}

func NewPositionDB(db *gorm.DB) INetPositionDB {
	db.AutoMigrate(&models.NetPosition{})
	return &NetPositionDB{db}
}

func (repositories *NetPositionDB) GetBySymbol(symbol string) (*models.NetPosition, error) {
	var position models.NetPosition
	tx := repositories.DB.First(&position, "symbol = ?", symbol)
	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, tx.Error
	}
	return &position, nil
}

func (repositories *NetPositionDB) Create(position *models.NetPosition) (*models.NetPosition, error) {
	if err := repositories.DB.Create(position).Error; err != nil {
		return nil, err
	}
	return position, nil
}

func (repositories *NetPositionDB) Update(position *models.NetPosition) (*models.NetPosition, error) {
	if err := repositories.DB.Save(position).Error; err != nil {
		return nil, err
	}
	return position, nil
}
