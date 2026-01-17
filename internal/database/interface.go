package database

import "github.com/saviganga/flolyt/internal/database/tables"

type Repository interface {
	FetchAirByteAccessToken() (tables.MTDocAirbyteAccessToken, error)
	CreateAirByteAccessToken(accessToken tables.MTDocAirbyteAccessToken) (tables.MTDocAirbyteAccessToken, error)
	UpdateAirByteAccessToken(fieldsToUpdate map[string]any) (tables.MTDocAirbyteAccessToken, error)
	FetchOrganisationSourceBySourceType(organisationID, sourceType string) (tables.MTDocAirByteOrganisationSources, error)
	FetchDestinationByName(destinationName string) (tables.MTDocAirByteDestinations, error)
	CreateOrganisationSource(source tables.MTDocAirByteOrganisationSources) (tables.MTDocAirByteOrganisationSources, error)
	CreateDestination(destination tables.MTDocAirByteDestinations) (tables.MTDocAirByteDestinations, error)
	CreateOrganisationConnection(connection tables.MTDocAirByteOrganisationConnections) (tables.MTDocAirByteOrganisationConnections, error)
	FetchConnectionByID(organisationID, connectionID string) (tables.MTDocAirByteOrganisationConnections, error)
}
