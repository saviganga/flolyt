package database

import (
	"time"

	analyticsSerializer "github.com/saviganga/flolyt/internal/database/serializers/analytics"
	"github.com/saviganga/flolyt/internal/database/tables"
)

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

	FetchOrganisationSources(companyID string, page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteOrganisationSources, PaginationData, error)
	FetchDestinations(page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteDestinations, PaginationData, error)
	FetchOrgConnections(companyID string, page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteOrganisationConnections, PaginationData, error)

	FetchActiveUsers(companyID string, month time.Time) (analyticsSerializer.ActiveUsersCount, error)
	FetchCompanyStalledActivationUsers(companyID string) (analyticsSerializer.InactiveUsersCount, error)
	FetchStalledActivationCount() (analyticsSerializer.StalledActivationCount, error)
	FetchPredictiveLifecycleFunnel(companyID string) (analyticsSerializer.PredictiveLifecycleFunnel, error)
	FetchCampaignPerformance(companyID string) ([]analyticsSerializer.CampaignPerformance, error)
	FetchChurnRate(companyID string) (analyticsSerializer.ChurnRate, error)
	FetchSegmentAnalytics(companyID string) ([]analyticsSerializer.SegmentAnalytics, error)
}
