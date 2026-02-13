package services

import (
	"github.com/saviganga/flolyt/config"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/logger"
	analyticsService "github.com/saviganga/flolyt/internal/services/analytics"
	dataIngestService "github.com/saviganga/flolyt/internal/services/data_ingest"
	organisationService "github.com/saviganga/flolyt/internal/services/organisations"
)

type Bundle struct {
	DataIngestService   *dataIngestService.DataIngestService
	OrganisationService *organisationService.OrganisationService
	AnalyticsService    *analyticsService.AnalyticsService
}

func NewBundle(
	repo database.Repository, cfg *config.Config, log logger.Logger, dataIngestProvider dataIngestProvider.DataIngestProvider,
) *Bundle {
	return &Bundle{
		DataIngestService:   dataIngestService.NewDataIngestService(log, repo, dataIngestProvider),
		OrganisationService: organisationService.NewOrganisationService(log, repo, *dataIngestService.NewDataIngestService(log, repo, dataIngestProvider)),
		AnalyticsService:    analyticsService.NewAnalyticsService(log, repo),
	}
}
