package database

import "github.com/saviganga/flolyt/internal/database/tables"

type Repository interface {
	FetchAirByteAccessToken() (tables.MTDocAirbyteAccessToken, error)
	CreateAirByteAccessToken(accessToken tables.MTDocAirbyteAccessToken) (tables.MTDocAirbyteAccessToken, error)
	UpdateAirByteAccessToken(fieldsToUpdate map[string]any) (tables.MTDocAirbyteAccessToken, error)
	FetchOrganisationSourceBySourceType(organisationID, sourceType string) (tables.MTDocAirByteOrganisationSources, error)
	CreateOrganisationSource(source tables.MTDocAirByteOrganisationSources) (tables.MTDocAirByteOrganisationSources, error)
	CreateDestination(destination tables.MTDocAirByteDestinations) (tables.MTDocAirByteDestinations, error)
}
