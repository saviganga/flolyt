package hello_handler

import (
	"net/http"

	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/common/constants"
)

func Hello() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "Welcome to flolyt 😏", nil)

		utils.SendPublicAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}
