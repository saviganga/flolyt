package services

import (
	"github.com/saviganga/flolyt/config"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/logger"
	dataIngestService "github.com/saviganga/flolyt/internal/services/data_ingest"
)

type Bundle struct {
	DataIngestService *dataIngestService.DataIngestService
}

func NewBundle(
	repo database.Repository, cfg *config.Config, log logger.Logger, dataIngestProvider dataIngestProvider.DataIngestProvider,
) *Bundle {
	return &Bundle{
		DataIngestService: dataIngestService.NewDataIngestService(log, repo, dataIngestProvider),
	}
}
