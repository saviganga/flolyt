package data_ingest_handler

import (
	"net/http"

	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/common/constants"
	"github.com/saviganga/flolyt/config"
	dataIngestService "github.com/saviganga/flolyt/internal/services/data_ingest"
)

func CreateAirByteAccessToken(dataIngestService *dataIngestService.DataIngestService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		accessToken, err := dataIngestService.CreateAccessToken()
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", accessToken)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func FetchAirByteAccessToken(dataIngestService *dataIngestService.DataIngestService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		accessToken, err := dataIngestService.FetchAccessToken()
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", accessToken)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func CreateDestination(dataIngestionService *dataIngestService.DataIngestService, cfg *config.Config) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		destination, err := dataIngestionService.CreateDestination(cfg)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", destination)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}

}
