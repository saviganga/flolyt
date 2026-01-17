package dto

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

type CreateOrganisationSourcePayload struct {
	OrganisationID       string     `json:"organisation_id" validate:"required"`
	SourceType           string     `json:"source_type" validate:"required"`
	Name                 string     `json:"name" validate:"required"`
	ClientID             string     `json:"client_id"`
	ClientSecret         string     `json:"client_secret"`
	RefreshToken         string     `json:"refresh_token"`
	CredentialsTitle     string     `json:"credentials_title"`
	AccessToken          string     `json:"access_token"`
	APIToken             string     `json:"api_token"`
	ReplicationStartDate string     `json:"replication_start_date"`
	StartDate            *time.Time `json:"start_date"`
	DCRegion             string     `json:"dc_region"`
	Environment          string     `json:"environment"`
	StartDateTime        *time.Time `json:"start_datetime"`
	Edition              string     `json:"edition"`
	PrivateKey           string     `json:"private_key"`
	DomainRegion         string     `json:"domain_region"`
	AccountToken         string     `json:"account_token"`
	ServerToken          string     `json:"server_token"`
}

type CreateOrganisationConnectionPayload struct {
	OrganisationID string `json:"organisation_id" validate:"required"`
	SourceType     string `json:"source_type" validate:"required"`
	Name           string `json:"name" validate:"required"`
}

type TriggerConnectionSyncPayload struct {
	OrganisationID string `json:"organisation_id" validate:"required"`
	ConnectionID   string `json:"connection_id" validate:"required"`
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
