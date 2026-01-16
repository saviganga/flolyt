package dto

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

type CreateOrganisationSourcePayload struct {
	OrganisationID string     `json:"organisation_id" validate:"required"`
	SourceType     string     `json:"source_type" validate:"required"`
	Name           string     `json:"name" validate:"required"`
	ClientID       string     `json:"client_id"`
	ClientSecret   string     `json:"client_secret"`
	RefreshToken   string     `json:"refresh_token"`
	StartDate      *time.Time `json:"start_date"`
}

type CreateOrganisationConnectionPayload struct {
	OrganisationID string `json:"organisation_id" validate:"required"`
	SourceType     string `json:"source_type" validate:"required"`
	Name           string `json:"name" validate:"required"`
}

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
