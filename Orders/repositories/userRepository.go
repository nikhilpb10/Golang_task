package repositories

import (
	"orders/models"

	"gorm.io/gorm"
)

type IUserRepository interface {
	CreateUser(user *models.User) (*models.User, error)
	// GetUserById(id uint) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &UserRepository{db}
}

func (repository *UserRepository) CreateUser(user *models.User) (*models.User, error) {
	result := repository.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

// func (repository *userRepository) GetUserById(db *gorm.DB, id uint) (*models.User, error) {
// 	var user models.User
// 	err := db.First(&user, id).Error
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &user, nil
// }

func (repository *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := repository.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
