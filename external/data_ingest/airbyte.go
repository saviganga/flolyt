package dataingest

import (
	"encoding/json"
	"fmt"

	"github.com/saviganga/flolyt/config"
	"github.com/saviganga/flolyt/internal/utils/httputil"
)

type AirByte struct {
	clientID     string
	clientSecret string
	workspaceID  string
	baseURL      string
}

func NewAirByte(env *config.Config) *AirByte {
	return &AirByte{
		clientID:     env.AirByteClientID,
		clientSecret: env.AirByteClientSecret,
		workspaceID:  env.AirByteWorkspaceID,
		baseURL:      env.AirByteBaseURL,
	}
}

func (a *AirByte) GetAccessToken() (string, error) {

	// set up url
	url := fmt.Sprintf("%s/v1/applications/token", a.baseURL)

	// set up payload
	payload := map[string]string{
		"client_id":     a.clientID,
		"client_secret": a.clientSecret,
		"grant_type":    "client_credentials",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// set up headers
	headers := map[string]string{
		"accept":       "application/json",
		"content-type": "application/json",
	}

	// set up response models
	var successResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}

	var errorResp struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &successResp,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call shared http util
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		return "", err
	}

	if successResp.AccessToken == "" {
		return "", fmt.Errorf("access token not returned")
	}

	return successResp.AccessToken, nil
}
