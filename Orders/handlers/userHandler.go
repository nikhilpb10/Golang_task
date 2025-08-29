package handlers

import (
	"orders/business"
	"orders/constants"
	"orders/models"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	service *business.UserService
}

func NewRegistrationController(service *business.UserService) *UserController {
	return &UserController{
		service: service,
	}
}

func (controller *UserController) HandleCreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constants.InvalidRequest)
	}

	user, err := controller.service.CreateUser(&req)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

func (controller *UserController) HandleGetUserByEmail(c *fiber.Ctx) error {
	email := c.Params("email")
	if email == "" {
		return fiber.NewError(fiber.StatusBadRequest, constants.EmailNotFound)
	}

	user, err := controller.service.GetUserByEmail(email)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, constants.UserNotFound)
	}

	return c.JSON(user)
}
