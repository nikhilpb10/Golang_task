package constants

import "errors"

const (
	BadRequest = "Invalid request body"
)

// validation errors
var (
	RequireNameFeild   = errors.New("name is required")
	RequireEmailFeild  = errors.New("email is required")
	RequirePhoneNumber = errors.New("phoneNumber is Required")
)
