package dataingest

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/saviganga/flolyt/api/v1/dto"
	appErrors "github.com/saviganga/flolyt/common/errors"
	"github.com/saviganga/flolyt/config"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/database/tables"
	"github.com/saviganga/flolyt/internal/logger"
)

type DataIngestService struct {
	log                logger.Logger
	repo               database.Repository
	dataIngestProvider dataIngestProvider.DataIngestProvider
}

func NewDataIngestService(log logger.Logger, repo database.Repository, dataIngestProvider dataIngestProvider.DataIngestProvider) *DataIngestService {
	return &DataIngestService{
		log:                log,
		repo:               repo,
		dataIngestProvider: dataIngestProvider,
	}
}

func (d *DataIngestService) FetchAccessToken() (accessToken tables.MTDocAirbyteAccessToken, err error) {
	accessToken, err = d.repo.FetchAirByteAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return accessToken, &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}
		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return accessToken, &appErrors.PublicError{
				Message: "record not found",
				Err:     appErrors.ErrRecordNotFound,
				Code:    400,
			}
		}
		return accessToken, appErrors.ErrGeneric
	}

	if time.Now().After(accessToken.ExpiryDate) {
		d.log.Error(fmt.Errorf("access token expired: %w", err), logger.ComponentAirByteService, "")
		newAccessTokenString, newAccessTokenStringErr := d.dataIngestProvider.GetAccessToken()
		if newAccessTokenStringErr != nil {
			d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
			return accessToken, appErrors.ErrGenericErr
		}
		newExpiry := time.Now().Add(15 * time.Minute)
		accessToken.AccessToken = newAccessTokenString
		accessToken.ExpiryDate = newExpiry
		t := newExpiry.Format(time.RFC3339)
		fieldsToUpdate := map[string]any{
			"access_token": newAccessTokenString,
			"expiry_date":  t,
		}
		_, err = d.repo.UpdateAirByteAccessToken(fieldsToUpdate)
		if err != nil {
			d.log.Error(fmt.Errorf("failed to update airbyte access token: %w", err), logger.ComponentDatabase, "")
			return accessToken, appErrors.ErrGenericErr
		}
		return accessToken, nil
	}

	return accessToken, nil
}

func (d *DataIngestService) CreateAccessToken() (accessToken tables.MTDocAirbyteAccessToken, err error) {

	accessTokenString, err := d.dataIngestProvider.GetAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
		return accessToken, appErrors.ErrGenericErr
	}

	accessToken.AccessToken = accessTokenString
	accessToken.ExpiryDate = time.Now().Add(15 * time.Minute)

	accessToken, err = d.repo.CreateAirByteAccessToken(accessToken)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
		return accessToken, appErrors.ErrGenericErr
	}

	return accessToken, err

}

func (d *DataIngestService) CreateOrganisationSource(payload dto.CreateOrganisationSourcePayload) (sourceID string, err error) {

	var pubErr *appErrors.PublicError
	sourceConfig := dataIngestProvider.CreateAirByteSourceConfig{
		Name:                   payload.Name,
		ClientID:               payload.ClientID,
		ClientSecret:           payload.ClientSecret,
		RefreshToken:           payload.RefreshToken,
		StartDate:              payload.StartDate,
		CredentialsTitle:       payload.CredentialsTitle,
		AccessToken:            payload.AccessToken,
		APIToken:               payload.APIToken,
		ReplicationStartDate:   payload.ReplicationStartDate,
		DCRegion:               payload.DCRegion,
		Environment:            payload.Environment,
		StartDateTime:          payload.StartDateTime,
		Edition:                payload.Edition,
		PrivateKey:             payload.PrivateKey,
		DomainRegion:           payload.DomainRegion,
		AccountToken:           payload.AccountToken,
		ServerToken:            payload.ServerToken,
		AuthType:               payload.AuthType,
		OptionTitle:            payload.OptionTitle,
		APISecret:              payload.APISecret,
		Username:               payload.Username,
		Secret:                 payload.Secret,
		ProjectID:              payload.ProjectID,
		Query:                  payload.Query,
		EndDate:                payload.EndDate,
		LinkedinOrganisationID: payload.LinkedinOrganisationID,
		TimeGranularityType:    payload.TimeGranularityType,
		AuthMethod:             payload.AuthMethod,

		Shop:                                payload.Shop,
		BulkWindowInDays:                    payload.BulkWindowInDays,
		FetchTeansactionsUserID:             payload.FetchTeansactionsUserID,
		JobProductVariantsIncludePresPrices: payload.JobProductVariantsIncludePresPrices,
		JobTerminationThreshold:             payload.JobTerminationThreshold,
		JobCheckpointInterval:               payload.JobCheckpointInterval,
		APIPassword:                         payload.APIPassword,

		BatchSize:          payload.BatchSize,
		SpreadsheetID:      payload.SpreadsheetID,
		NamesConversion:    payload.NamesConversion,
		ServiceAccountInfo: payload.ServiceAccountInfo,

		DataRegion:       payload.DataRegion,
		RequestTimeRange: payload.RequestTimeRange,
		SecretKey:        payload.SecretKey,

		PropertyIDs:              payload.PropertyIDs,
		DateRangesStartDate:      &payload.DateRangesStartDate,
		WindowInDays:             payload.BulkWindowInDays,
		LookbackWindow:           payload.BulkWindowInDays,
		KeepEmtyRows:             payload.KeepEmtyRows,
		ConvertConverstionsEvent: payload.ConvertConverstionsEvent,

		Host:               payload.Host,
		Role:               payload.Role,
		Warehouse:          payload.Warehouse,
		Database:           payload.Database,
		Schema:             payload.Schema,
		JDBCURLParams:      payload.JDBCURLParams,
		PrivateKeyPassword: payload.PrivateKeyPassword,
		Password:           payload.Password,
		Port:               payload.Port,
		SSL:                payload.SSL,

		ClusterType:                      payload.ClusterType,
		ConnectionString:                 payload.ConnectionString,
		AuthSource:                       payload.AuthSource,
		SchemaEnforced:                   payload.SchemaEnforced,
		InitialWaitingSeconds:            payload.InitialWaitingSeconds,
		QueueSize:                        payload.QueueSize,
		DiscoverSampleSize:               payload.DiscoverSampleSize,
		InvalidCDCCursorPositionBehavior: payload.InvalidCDCCursorPositionBehavior,
		UpdateCaptureMode:                payload.UpdateCaptureMode,
		InitialLoadTimeoutHours:          payload.InitialLoadTimeoutHours,
		DatabaseConfig:                   payload.DatabaseConfig,
	}

	accessToken, err := d.FetchAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentAirByteService, "")
		if errors.As(err, &pubErr) {
			return "", pubErr
		}
		return "", &appErrors.PublicError{
			Message: "failed",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}

	}

	sourceID, err = d.dataIngestProvider.CreateSource(strings.ToLower(payload.SourceType), accessToken.AccessToken, sourceConfig)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentAirByteService, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return "", &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		return "", &appErrors.PublicError{
			Message: "failed to create source",
			Err:     appErrors.ErrGenericErr,
			Code:    400,
		}

	}

	return sourceID, err

}

func (d *DataIngestService) CreateDestination(cfg *config.Config, payload dto.CreateDestinationPayload) (destination tables.MTDocAirByteDestinations, err error) {

	var pubErr *appErrors.PublicError
	// form destination object
	destinationConfig := dataIngestProvider.CreateAirByteDestinationConfig{
		Name:        payload.Name,
		WorkspaceID: cfg.AirByteWorkspaceID,
		Host:        payload.Host,
		Port:        payload.Port,
		Database:    payload.Database,
		Schema:      payload.Schema,
		Username:    payload.Username,
		Password:    payload.Password,
	}

	// get access token
	accessToken, err := d.FetchAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentAirByteService, "")
		if errors.As(err, &pubErr) {
			return destination, pubErr
		}
		return destination, &appErrors.PublicError{
			Message: "failed",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}

	}

	// make call to external service
	destinationID, err := d.dataIngestProvider.CreateDestination("postgres", accessToken.AccessToken, destinationConfig)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to create destination: %w", err), logger.ComponentAirByteService, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return destination, &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		return destination, &appErrors.PublicError{
			Message: "failed to create connection",
			Err:     appErrors.ErrGenericErr,
			Code:    400,
		}

	}

	// save in db
	destinationObj := tables.MTDocAirByteDestinations{
		DestinationType: "postgres",
		DestinationID:   destinationID,
		Name:            destinationConfig.Name,
	}
	destination, err = d.repo.CreateDestination(destinationObj)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to create destination: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return destination, &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		return destination, &appErrors.PublicError{
			Message: "failed to create destination",
			Err:     appErrors.ErrGenericErr,
			Code:    400,
		}

	}

	// return
	return destination, nil

}

func (d *DataIngestService) CreateOrganisationConnection(payload dto.CreateOrganisationConnectionPayload, sourceID, destinationID string) (connectionID string, err error) {

	var pubErr *appErrors.PublicError
	connectionConfig := dataIngestProvider.CreatAirbyteConnectionConfig{
		Name:      payload.Name,
		SourceID:  sourceID,
		Streams:   payload.Streams,
		Prefix:    payload.Prefix,
		Namespace: payload.Namespace,
	}

	accessToken, err := d.FetchAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentAirByteService, "")
		if errors.As(err, &pubErr) {
			return "", pubErr
		}
		return "", &appErrors.PublicError{
			Message: "failed",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}

	}

	sourceID, err = d.dataIngestProvider.CreateConnection(destinationID, accessToken.AccessToken, connectionConfig)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to create organisation connection: %w", err), logger.ComponentAirByteService, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return "", &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		return "", &appErrors.PublicError{
			Message: "failed to create connection",
			Err:     appErrors.ErrGenericErr,
			Code:    400,
		}

	}

	return connectionID, err

}

func (d *DataIngestService) TriggerSync(connectionID string) error {

	var pubErr *appErrors.PublicError

	accessToken, err := d.FetchAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentAirByteService, "")
		if errors.As(err, &pubErr) {
			return pubErr
		}
		return &appErrors.PublicError{
			Message: "failed",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}

	}

	err = d.dataIngestProvider.TriggerSync(connectionID, accessToken.AccessToken)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to trigger organisation connection: %w", err), logger.ComponentAirByteService, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		return &appErrors.PublicError{
			Message: "failed to trigger sync",
			Err:     appErrors.ErrGenericErr,
			Code:    400,
		}

	}

	return nil

}

func (d *DataIngestService) FetchDestinations(filters dto.DestinationFilter, logTraceID string) (out dto.GenericPaginatedResponse, err error) {

	connections, paginationData, err := d.repo.FetchDestinations(filters.PageNumber, filters.PageSize, filters.SortBy, dto.ToMap(filters))
	if err != nil {
		d.log.Error(fmt.Errorf("unable to fetch destinations: %w", err), logger.ComponentDatabase, logTraceID)
		return out, errors.New("unable to fetch destinations")
	}

	return dto.GenericPaginatedResponse{
		Data:        connections,
		TotalItems:  paginationData.TotalItems,
		TotalPages:  paginationData.TotalPages,
		CurrentPage: paginationData.CurrentPage,
	}, nil

}
