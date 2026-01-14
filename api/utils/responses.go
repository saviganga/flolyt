package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/saviganga/flolyt/api/v1/dto"
	appErrors "github.com/saviganga/flolyt/common/errors"
)

type PublicAPIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PublicPaginatedAPIResponse struct {
	Code        int         `json:"code"`
	Status      string      `json:"status"`
	Message     string      `json:"message"`
	Data        interface{} `json:"data,omitempty"`
	TotalItems  int         `json:"total_items"`
	TotalPages  int         `json:"total_pages"`
	CurrentPage int         `json:"current_page"`
}

func SendAPIResponse(w http.ResponseWriter, r *http.Request, statusCode int, payload interface{}) {
	// --- Send response to client immediately ---
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		return
	}

	// --- Run audit trail asynchronously ---
	go func(_ *http.Request, _ int, _ interface{}) {
		// make a copy to avoid mutation issues
		defer func() {
			if rec := recover(); rec != nil {
				fmt.Println("Recovered in audit trail:", rec)
			}
		}()
	}(r.Clone(r.Context()), statusCode, payload)
}

func SendInvalidPayloadAPIErrorResponse(w http.ResponseWriter, r *http.Request, statusCode int, err error) {
	errStr := dto.ValidationErrorToText(err)
	payload := map[string]interface{}{
		"error": errStr,
	}
	SendAPIResponse(w, r, statusCode, payload)
}

func SendAPIErrorResponse(w http.ResponseWriter, r *http.Request, statusCode int, err error) {
	errStr := err.Error()

	words := strings.Fields(errStr)
	var formattedErr string
	if len(words) > 1 {
		formattedErr = strings.ToUpper(string(errStr[0])) + errStr[1:]
	} else {
		formattedErr = errStr
	}

	SendAPIResponse(w, r, statusCode, ErrorResponse{
		Code:      statusCode,
		RequestID: middleware.GetReqID(r.Context()),
		Error:     formattedErr,
	})
}

func BuildNewPublicError(w http.ResponseWriter, r *http.Request, appErr error) {
	var pubErr *appErrors.PublicError
	var publicMessage string
	var statusCode int

	if errors.As(appErr, &pubErr) {
		statusCode = pubErr.Code
		publicMessage = pubErr.Message
	} else {
		// not a custom error. default to internal server error
		statusCode = http.StatusInternalServerError
		publicMessage = appErrors.ErrGeneric.Error()
	}

	SendAPIResponse(w, r, statusCode, ErrorResponse{
		Code:      statusCode,
		RequestID: middleware.GetReqID(r.Context()),
		Error:     publicMessage,
	})
}

func SendBooleanAPIErrorResponse(w http.ResponseWriter, r *http.Request, statusCode int, err error, isUpdated bool) {
	errStr := err.Error()

	words := strings.Fields(errStr)
	var formattedErr string
	if len(words) > 1 {
		formattedErr = strings.ToUpper(string(errStr[0])) + errStr[1:]
	} else {
		formattedErr = errStr
	}

	payload := map[string]interface{}{
		"error": formattedErr,
		"data":  isUpdated,
	}
	SendAPIResponse(w, r, statusCode, payload)
}

func SendPublicAPIResponse(w http.ResponseWriter, _ *http.Request, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
	}
}

func isSuccessResponse(statusCode int) bool {
	return statusCode >= 200 && statusCode < 300
}

func StatusCodeFromError(err error) int {
	if errors.Is(err, appErrors.ErrInternalServer) {
		return http.StatusInternalServerError
	}
	if errors.Is(err, appErrors.ErrExtServiceProviderUnavailable) {
		return http.StatusServiceUnavailable
	}

	if errors.Is(err, appErrors.ErrOperationNotAllowed) {
		return http.StatusConflict
	}
	if errors.Is(err, appErrors.ErrInvalidSession) {
		return http.StatusUnauthorized
	}

	return http.StatusBadRequest
}

func CreateResponsePayload(status string, message string, data ...interface{}) PublicAPIResponse {
	response := PublicAPIResponse{
		Status:  status,
		Message: message,
	}

	if len(data) > 0 && data[0] != nil {
		response.Data = data
	}

	return response
}

func CreatePaginatedResponse(status string, message string, paginated map[string]interface{}) PublicPaginatedAPIResponse {
	resp := PublicPaginatedAPIResponse{
		Code:    http.StatusOK,
		Status:  status,
		Message: message,
	}

	// Extract fields safely
	if data, ok := paginated["data"]; ok {
		resp.Data = data
	}

	if totalItems, ok := paginated["total_items"]; ok {
		resp.TotalItems = totalItems.(int)
	}

	if totalPages, ok := paginated["total_pages"]; ok {
		resp.TotalPages = totalPages.(int)
	}

	if currentPage, ok := paginated["current_page"]; ok {
		resp.CurrentPage = currentPage.(int)
	}

	return resp
}

type ErrorResponse struct {
	Code      int    `json:"code"`
	RequestID string `json:"request_id"`
	Error     string `json:"error"`
}
