package analytics_handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	analyticsService "github.com/saviganga/flolyt/internal/services/analytics"

	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/common/constants"
)

func FetchActiveUsers(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		monthParam := r.URL.Query().Get("month")
		if monthParam == "" {
			http.Error(w, "month query parameter is required (format YYYY-MM)", http.StatusBadRequest)
			return
		}

		activeUsersCount, err := analyticsService.FetchActiveUsers(companyID, monthParam)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", activeUsersCount)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func FetchStalledActivationCount(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		stalledActivations, err := analyticsService.FetchStalledActivationCount()
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", stalledActivations)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func FetchInactiveUsers(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		inactiveUsersCount, err := analyticsService.FetchInactiveUsers(companyID)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", inactiveUsersCount)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)
	}
}

func FetchPredictiveLifecycleFunnel(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		lifecycleFunnel, err := analyticsService.FetchPredictiveLifecycleFunnel(companyID)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", lifecycleFunnel)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)

	}
}

func FetchCampaignPerformance(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		campaignPerformance, err := analyticsService.FetchCampaignPerformance(companyID)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", campaignPerformance)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)

	}
}

func FetchChurnRate(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		churnRate, err := analyticsService.FetchChurnRate(companyID)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", churnRate)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)

	}
}

func FetchSegmentAnalytics(analyticsService *analyticsService.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		companyID := chi.URLParam(r, constants.URLParamCompanyID)
		if companyID == "" {
			utils.SendAPIErrorResponse(w, r, http.StatusBadRequest, errors.New("company id is required"))
			return
		}

		segmentAnalytics, err := analyticsService.FetchSegmentAnalytics(companyID)
		if err != nil {
			utils.BuildNewPublicError(w, r, err)
			return
		}

		responsePayload := utils.CreateResponsePayload(constants.SuccessStatus, "success", segmentAnalytics)
		utils.SendAPIResponse(w, r, http.StatusOK, responsePayload)

	}
}
