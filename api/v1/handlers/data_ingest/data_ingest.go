package data_ingest_handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/api/v1/dto"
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


func FetchAirByteSourceFields() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// accessToken, err := dataIngestService.FetchAccessToken()
		// if err != nil {
		// 	utils.BuildNewPublicError(w, r, err)
		// 	return
		// }

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", constants.SourceFields)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func CreateDestination(dataIngestionService *dataIngestService.DataIngestService, cfg *config.Config) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		var payload dto.CreateDestinationPayload
		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, err)
			return
		}

		defer func(Body io.ReadCloser) {
			err = Body.Close()
		}(r.Body)

		// validate request
		if err = dto.Validate(payload); err != nil {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, err)
			return
		}

		destination, err := dataIngestionService.CreateDestination(cfg, payload)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", destination)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}

}

func FetchDestinations(dataIngestService *dataIngestService.DataIngestService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cf, err := dto.ParseQueryParams[dto.DestinationFilter](r)
		if err != nil {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, err)
		}

		out, err := dataIngestService.FetchDestinations(cf, middleware.GetReqID(r.Context()))
		if err != nil {
			utils.SendAPIErrorResponse(w, r, utils.StatusCodeFromError(err), err)
			return
		}

		utils.SendAPIResponse(w, r, http.StatusOK, out)

	}
}
