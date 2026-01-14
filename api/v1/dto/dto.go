package dto

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func ValidationErrorToText(err error) string {
	if err == nil {
		return ""
	}

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrors {
			switch fieldErr.Tag() {
			case "required":
				return fmt.Sprintf("%s is required", fieldErr.Field())
			case "len":
				return fmt.Sprintf("%s must be exactly %s characters long", fieldErr.Field(), fieldErr.Param())
			case "numeric":
				return fmt.Sprintf("%s must contain only numbers", fieldErr.Field())
			default:
				return fmt.Sprintf("Invalid input for %s", fieldErr.Field())
			}
		}
	}
	return "Invalid request"
}
