package organisations_handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/api/v1/dto"
	"github.com/saviganga/flolyt/common/constants"
	organisationService "github.com/saviganga/flolyt/internal/services/organisations"
)

func CreateOrganisationSource(organisationService *organisationService.OrganisationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var payload dto.CreateOrganisationSourcePayload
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

		source, err := organisationService.CreateOrganisationSource(payload)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", source)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func CreateOrganisationConnection(organisationService *organisationService.OrganisationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var payload dto.CreateOrganisationConnectionPayload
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

		connection, err := organisationService.CreateOrganisationConnection(payload)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", connection)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func SyncData(organisationService *organisationService.OrganisationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var payload dto.TriggerConnectionSyncPayload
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

		err = organisationService.CreateConnectionSync(payload)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", nil)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func FetchOrganisationSources(organisationService *organisationService.OrganisationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
		}

		cf, err := dto.ParseQueryParams[dto.OrganisationSourceFilter](r)
		if err != nil {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, err)
		}

		out, err := organisationService.FetchOrganisationSources(companyID, cf, middleware.GetReqID(r.Context()))
		if err != nil {
			utils.SendAPIErrorResponse(w, r, utils.StatusCodeFromError(err), err)
			return
		}

		utils.SendAPIResponse(w, r, http.StatusOK, out)

	}
}

func FetchOrganisationConnections(organisationService *organisationService.OrganisationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
		}

		cf, err := dto.ParseQueryParams[dto.OrganisationConnectionFilter](r)
		if err != nil {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, err)
		}

		out, err := organisationService.FetchOrganisationConnections(companyID, cf, middleware.GetReqID(r.Context()))
		if err != nil {
			utils.SendAPIErrorResponse(w, r, utils.StatusCodeFromError(err), err)
			return
		}

		utils.SendAPIResponse(w, r, http.StatusOK, out)

	}
}
