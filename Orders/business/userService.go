package business

import (
	"errors"
	"orders/models"
	"orders/repositories"
)

type UserService struct {
	repositories.UserRepository
}

type IUserService interface {
	CreateUser(req *models.CreateUserRequest) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

func NewUserService(userCreation repositories.UserRepository) IUserService {
	return &UserService{userCreation}
}

func (service *UserService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
	existingUser, _ := service.GetUserByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("user already exists with this email")
	}

	user := &models.User{
		Name:  req.Name,
		Email: req.Email,
	}
	return service.CreateUser(user)
}

func (service *UserService) GetUserByEmail(email string) (*models.User, error) {
	return service.GetUserByEmail(email)
}
