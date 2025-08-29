package handlers

import (
	"errors"
	"strconv"
	"time"
	"users-service/audit"
	"users-service/database"
	"users-service/models"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type UserHandler struct {
	database.IUserDB // prmoted field
}

type IUserHandler interface {
	CreateUser(c *fiber.Ctx) error
	GetUserBy(c *fiber.Ctx) error
	GetUsersByLimit(c *fiber.Ctx) error
	UpdateUserDetails(c *fiber.Ctx) error
	DeleteUserDetails(c *fiber.Ctx) error
}

func NewUserHandler(iuserdb database.IUserDB) IUserHandler {
	return &UserHandler{iuserdb}
}

func (uh *UserHandler) CreateUser(c *fiber.Ctx) error {
	user := new(models.User)
	err := c.BodyParser(user)
	if err != nil {
		return err
	}

	err = user.Validate()
	if err != nil {
		return err
	}

	user.Status = "active"
	user.LastModified = time.Now().Unix()

	user, err = uh.Create(user)
	if err != nil {
		return err
	}
	audit.LogAction(user, "create")
	return c.JSON(user)
}

func (uh *UserHandler) GetUserBy(c *fiber.Ctx) error {
	id := c.Params("id") // Retrieves the value of ":id"

	_, err := strconv.Atoi(id)
	if err != nil {
		return errors.New("invalid id")
	}

	user, err := uh.GetBy(id)
	if err != nil {
		log.Err(err).Msg("data might not be available or some sql issue")
		return errors.New("something went wrong or no data available with that id")
	}

	return c.JSON(user)
}

func (uh *UserHandler) GetUsersByLimit(c *fiber.Ctx) error {
	limit := c.Params("limit") // Retrieves the value of ":id"

	l, err := strconv.Atoi(limit)
	if err != nil {
		return errors.New("invalid limit")
	}

	offset := c.Params("offset") // Retrieves the value of ":id"

	of, err := strconv.Atoi(offset)
	if err != nil {
		return errors.New("invalid offset")
	}

	users, err := uh.GetByLimit(l, of)
	if err != nil {
		log.Err(err).Msg("data might not be available or some sql issue")
		return errors.New("something went wrong or no data available with that id")
	}

	return c.JSON(users)
}

func (uh *UserHandler) UpdateUserDetails(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := strconv.Atoi(id)
	if err != nil {
		return errors.New("invalid id")
	}

	user, err := uh.GetBy(id)
	if err != nil {
		log.Err(err).Msg("data might not be available or some sql issue")
		return errors.New("something went wrong or no data available with that id")
	}

	var input struct {
		Name   *string `json:"name"`
		Email  *string `json:"email"`
		Mobile *string `json:"mobile"`
	}

	err = c.BodyParser(&input)
	if err != nil {
		return err
	}

	if input.Name != nil {
		user.Name = *input.Name
	}
	if input.Email != nil {
		user.Email = *input.Email
	}
	if input.Mobile != nil {
		user.Mobile = *input.Mobile
	}
	user.LastModified = time.Now().Unix()

	updatedUser, err := uh.UpdateUser(user)
	if err != nil {
		return err
	}
	audit.LogAction(updatedUser, "update")
	return c.JSON(updatedUser)
}

func (uh *UserHandler) DeleteUserDetails(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return errors.New("Invalid ID")
	}

	user, err := uh.GetBy(idStr)
	if err != nil {
		return errors.New("User not found")
	}

	msg, err := uh.DeleteUser(uint(id))
	if err != nil {
		return err
	}
	audit.LogAction(user, "delete")

	return c.JSON(msg)
}
