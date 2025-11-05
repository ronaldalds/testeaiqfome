package util

import (
	"fmt"
	"unicode"

	"github.com/go-playground/validator/v10"
)

func ValidateStruct(data any) error {
	validate := validator.New()

	err := validate.Struct(data)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, err := range validationErrors {
				return fmt.Errorf(
					"invalid validation: failed on '%s' rule (value: '%v')",
					err.Tag(),
					err.Value(),
				)
			}
		}
		return fmt.Errorf("invalid data: %s", err.Error())
	}
	return nil
}

func ValidatePassword(password string) error {
	hasUpper := false
	hasSymbol := false
	hasNumber := false
	hasLength := len(password) >= 8

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasNumber = true
		case unicode.IsSymbol(r), unicode.IsPunct(r):
			hasSymbol = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("uppercase-password must contain at least one uppercase letter")
	}
	if !hasNumber {
		return fmt.Errorf("number-password must contain at least one number")
	}
	if !hasSymbol {
		return fmt.Errorf("symbol-password must contain at least one symbol")
	}
	if !hasLength {
		return fmt.Errorf("length-password must contain at least 8 characters")
	}

	return nil
}
