package models

import (
	"authentication/constants"
	"time"
)

type LoginRequestModel struct {
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	PhoneNumber uint64    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LoginResponseModel struct {
	Message string `json:"message"`
}

func (response *LoginRequestModel) Validate() error {
	if response.Name == "" {
		return constants.RequireNameFeild
	}
	if response.Email == "" {
		return constants.RequireEmailFeild
	}
	if response.PhoneNumber == 0 {
		return constants.RequirePhoneNumber
	}
	return nil
}
