package services

import (
	"github.com/saviganga/flolyt/config"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/logger"
	dataIngestService "github.com/saviganga/flolyt/internal/services/data_ingest"
	organisationService "github.com/saviganga/flolyt/internal/services/organisations"
)

type Bundle struct {
	DataIngestService   *dataIngestService.DataIngestService
	OrganisationService *organisationService.OrganisationService
}

func NewBundle(
	repo database.Repository, cfg *config.Config, log logger.Logger, dataIngestProvider dataIngestProvider.DataIngestProvider,
) *Bundle {
	return &Bundle{
		DataIngestService:   dataIngestService.NewDataIngestService(log, repo, dataIngestProvider),
		OrganisationService: organisationService.NewOrganisationService(log, repo, *dataIngestService.NewDataIngestService(log, repo, dataIngestProvider)),
	}
}
