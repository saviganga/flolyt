package organisations_handler

import (
	"encoding/json"
	"io"
	"net/http"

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
