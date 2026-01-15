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

	if err != nil {
		if !errors.Is(err, appErrors.ErrRecordNotFound) {
			o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentDatabase, "")
			return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrInternalServer
		}
	}

	// call airbyte provider to create source
	sourceID, err := o.dataIngestService.CreateOrganisationSource(payload)
	if err != nil {
		o.log.Error(fmt.Errorf("failed to create organisation source: %w", err), logger.ComponentAirByteService, "")
		return  tables.MTDocAirByteOrganisationSources{}, err
	}

	// add created source details to te db
	source := tables.MTDocAirByteOrganisationSources{
		OrganisationID: payload.OrganisationID,
		SourceType: payload.SourceType,
		SourceID: sourceID,
		Name: payload.Name,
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
