package organisations

import (
	"errors"
	"fmt"

	"github.com/saviganga/flolyt/api/v1/dto"
	appErrors "github.com/saviganga/flolyt/common/errors"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/database/tables"
	"github.com/saviganga/flolyt/internal/logger"
	dataIngestService "github.com/saviganga/flolyt/internal/services/data_ingest"
)

type OrganisationService struct {
	log               logger.Logger
	repo              database.Repository
	dataIngestService dataIngestService.DataIngestService
}

func NewOrganisationService(log logger.Logger, repo database.Repository, dataIngestService dataIngestService.DataIngestService) *OrganisationService {
	return &OrganisationService{
		log:               log,
		repo:              repo,
		dataIngestService: dataIngestService,
	}
}

func (o *OrganisationService) CreateOrganisationSource(payload dto.CreateOrganisationSourcePayload) (tables.MTDocAirByteOrganisationSources, error) {

	// check if the org alreadyb set the source up
	_, err := o.repo.FetchOrganisationSourceBySourceType(payload.OrganisationID, payload.SourceType)
	if err == nil {
		return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrRecordAlreadyExists
	}

	if !errors.Is(err, appErrors.ErrRecordNotFound) {
		o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentDatabase, "")
		return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrInternalServer
	}

	// call airbyte provider to create source
	sourceID, err := o.dataIngestService.CreateOrganisationSource(payload)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentAirByteService, "")
		return tables.MTDocAirByteOrganisationSources{}, err
	}

	// add created source details to te db
	source := tables.MTDocAirByteOrganisationSources{
		OrganisationID: payload.OrganisationID,
		SourceType:     payload.SourceType,
		SourceID:       sourceID,
		Name:           payload.Name,
	}

	source, err = o.repo.CreateOrganisationSource(source)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentDatabase, "")
		return tables.MTDocAirByteOrganisationSources{}, &appErrors.PublicError{
			Message: "server error",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}
	}

	return source, nil

}

func (o *OrganisationService) CreateOrganisationConnection(payload dto.CreateOrganisationConnectionPayload) (tables.MTDocAirByteOrganisationConnections, error) {

	// check if the org alreadyb set the source up
	source, err := o.repo.FetchOrganisationSourceBySourceType(payload.OrganisationID, payload.SourceType)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to validate organisation source: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return tables.MTDocAirByteOrganisationConnections{}, &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return tables.MTDocAirByteOrganisationConnections{}, &appErrors.PublicError{
				Message: "source not found",
				Err:     appErrors.ErrRecordNotFound,
				Code:    400,
			}
		}

	}

	// Get destination
	destination, err := o.repo.FetchDestinationByName("Postgres")
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return tables.MTDocAirByteOrganisationConnections{}, &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return tables.MTDocAirByteOrganisationConnections{}, &appErrors.PublicError{
				Message: "record not found",
				Err:     appErrors.ErrRecordNotFound,
				Code:    400,
			}
		}

	}

	fmt.Println(destination)

	// call airbyte provider to create source
	connectionID, err := o.dataIngestService.CreateOrganisationConnection(payload, source.SourceID, destination.DestinationID)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation connection: %w", err), logger.ComponentAirByteService, "")
		return tables.MTDocAirByteOrganisationConnections{}, err
	}

	// add created source details to te db
	connection := tables.MTDocAirByteOrganisationConnections{
		OrganisationID: payload.OrganisationID,
		ConnectionID:   connectionID,
		SourceID:       source.ID,
		DestinationID:  destination.ID,
		Name:           payload.Name,
	}

	connection, err = o.repo.CreateOrganisationConnection(connection)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation connection: %w", err), logger.ComponentDatabase, "")
		return tables.MTDocAirByteOrganisationConnections{}, &appErrors.PublicError{
			Message: "server error",
			Err:     appErrors.ErrInternalServer,
			Code:    500,
		}
	}

	return connection, nil

}

func (o *OrganisationService) CreateConnectionSync(payload dto.TriggerConnectionSyncPayload) error {

	// call airbyte provider to create source
	connection, err := o.repo.FetchConnectionByID(payload.OrganisationID, payload.ConnectionID)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to fetch organisation connection: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return &appErrors.PublicError{
				Message: "connection not found",
				Err:     appErrors.ErrRecordNotFound,
				Code:    400,
			}
		}

	}

	err = o.dataIngestService.TriggerSync(connection.ConnectionID)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to trigger connection: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return &appErrors.PublicError{
				Message: "server error",
				Err:     appErrors.ErrInternalServer,
				Code:    500,
			}
		}

		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return &appErrors.PublicError{
				Message: "connection not triggered",
				Err:     appErrors.ErrRecordNotFound,
				Code:    400,
			}
		}

	}

	return nil

}

func (o *OrganisationService) FetchOrganisationSources(companyID string, filters dto.OrganisationSourceFilter, logTraceID string) (out dto.GenericPaginatedResponse, err error) {

	sources, paginationData, err := o.repo.FetchOrganisationSources(companyID, filters.PageNumber, filters.PageSize, filters.SortBy, dto.ToMap(filters))
	if err != nil {
		o.log.Error(fmt.Errorf("unable to fetch organisation sources: %w", err), logger.ComponentDatabase, logTraceID)
		return out, errors.New("unable to fetch organisation sources")
	}

	return dto.GenericPaginatedResponse{
		Data:        sources,
		TotalItems:  paginationData.TotalItems,
		TotalPages:  paginationData.TotalPages,
		CurrentPage: paginationData.CurrentPage,
	}, nil

}

func (o *OrganisationService) FetchOrganisationConnections(companyID string, filters dto.OrganisationConnectionFilter, logTraceID string) (out dto.GenericPaginatedResponse, err error) {

	connections, paginationData, err := o.repo.FetchOrgConnections(companyID, filters.PageNumber, filters.PageSize, filters.SortBy, dto.ToMap(filters))
	if err != nil {
		o.log.Error(fmt.Errorf("unable to fetch organisation connections: %w", err), logger.ComponentDatabase, logTraceID)
		return out, errors.New("unable to fetch organisation connections")
	}

	return dto.GenericPaginatedResponse{
		Data:        connections,
		TotalItems:  paginationData.TotalItems,
		TotalPages:  paginationData.TotalPages,
		CurrentPage: paginationData.CurrentPage,
	}, nil

}
