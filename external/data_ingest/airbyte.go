package dataingest

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/saviganga/flolyt/common/constants"
	appErrors "github.com/saviganga/flolyt/common/errors"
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

func (a *AirByte) CreateSource(sourceType, accessToken string, sourceConfig CreateAirByteSourceConfig) (string, error) {

	// set up the url
	url := fmt.Sprintf("%s/v1/sources", a.baseURL)

	// set up payload (depends on sourceType)
	var payload map[string]any
	var err error

	switch sourceType {
	case constants.AirByteSourceTypeSalesForce:
		payload, err = createSalesForcePayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeHubSpot:
		payload, err = createHubSpotPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypePipeDrive:
		payload, err = createPipeDrivePayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeZoroCRM:
		payload, err = createZohoCRMPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeMailGun:
		payload, err = createMailgunPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypePostmarkApp:
		payload, err = createPostmarkPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	default:
		return "", appErrors.ErrUnsupportedFeature
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// set up headers
	auth := fmt.Sprintf("Bearer %s", accessToken)
	headers := map[string]string{
		"accept":        "application/json",
		"content-type":  "application/json",
		"authorization": auth,
	}

	// set up response model
	var successResp struct {
		SourceID string `json:"sourceId"`
	}

	var errorResp struct {
		Message  string `json:"message"`
		Embedded struct {
			Errors []AirbyteError `json:"errors"`
		} `json:"_embedded"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &successResp,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call httputil
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		return "", err
	}

	if errorResp.Message != "" {
		return "", fmt.Errorf("external service failed to create source: %s", errorResp.Message)
	}

	if successResp.SourceID == "" {
		return "", errors.New("sourceID not returned")
	}

	return successResp.SourceID, nil
}

func (a *AirByte) CreateDestination(destinationType, accessToken string, destinationConfig CreateAirByteDestinationConfig) (string, error) {

	// set up the url
	url := fmt.Sprintf("%s/v1/destinations", a.baseURL)

	// set up payload (depends on sourceType)
	if strings.ToLower(destinationType) != "postgres" {
		return "", errors.New("invalid dstination type")
	}

	payload := map[string]any{
		"name":        destinationConfig.Name,
		"workspaceId": destinationConfig.WorkspaceID,
		"configuration": map[string]any{
			"port":            destinationConfig.Port,
			"schema":          destinationConfig.Schema,
			"destinationType": strings.ToLower(destinationType),
			"host":            destinationConfig.Host,
			"database":        destinationConfig.Database,
			"username":        destinationConfig.Username,
			"password":        destinationConfig.Password,
			"ssl_mode": map[string]any{
				"mode": "disable",
			},
			"tunnel_method": map[string]any{
				"tunnel_method": "NO_TUNNEL",
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// set up headers
	auth := fmt.Sprintf("Bearer %s", accessToken)
	headers := map[string]string{
		"accept":        "application/json",
		"content-type":  "application/json",
		"authorization": auth,
	}

	// set up response model
	var successResp struct {
		DestinationID string `json:"destinationId"`
	}

	var errorResp struct {
		Message  string `json:"message"`
		Embedded struct {
			Errors []AirbyteError `json:"errors"`
		} `json:"_embedded"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &successResp,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call httputil
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		return "", err
	}

	// fmt.Println(errorResp)
	// fmt.Println(successResp)

	if errorResp.Message != "" {
		return "", fmt.Errorf("external service failed to create destination: %s", errorResp.Message)
	}

	if successResp.DestinationID == "" {
		return "", errors.New("destinationId not returned")
	}

	return successResp.DestinationID, nil
}

func (a *AirByte) CreateConnection(destinationID, accessToken string, connectionConfig CreatAirbyteConnectionConfig) (string, error) {
	// set up url
	url := fmt.Sprintf("%s/v1/connections", a.baseURL)

	// setup payload
	payload := map[string]any{
		"name":          connectionConfig.Name,
		"sourceId":      connectionConfig.SourceID,
		"destinationId": destinationID,

		"namespaceDefinition": "custom_format",
		"namespaceFormat":     "public",
		"prefix":              "sf_",

		"configurations": map[string]any{
			"streams": []any{
				map[string]any{
					"name":        "User",
					"syncMode":    "incremental_append",
					"cursorField": []string{"SystemModstamp"},
					"primaryKey":  [][]string{{"user_id", "company_id"}},
				},
			},
		},

		"schedule": map[string]any{
			"scheduleType": "manual",
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// setup headers
	auth := fmt.Sprintf("Bearer %s", accessToken)
	headers := map[string]string{
		"accept":        "application/json",
		"content-type":  "application/json",
		"authorization": auth,
	}

	// response model
	var successResp struct {
		ConnectionID string `json:"connectionId"`
	}

	var errorResp struct {
		Message  string `json:"message"`
		Embedded struct {
			Errors []AirbyteError `json:"errors"`
		} `json:"_embedded"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &successResp,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call httputil
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		return "", err
	}

	if errorResp.Message != "" {
		return "", fmt.Errorf("external service failed to create connection: %s", errorResp.Message)
	}

	if successResp.ConnectionID == "" {
		return "", errors.New("connectionID not returned")
	}

	return successResp.ConnectionID, nil

}

func (a *AirByte) TriggerSync(connectionID, accessToken string) error {

	// set up url
	url := fmt.Sprintf("%s/v1/jobs", a.baseURL)

	// payload
	payload := map[string]any{
		"connectionId": connectionID,
		"jobType":      "sync",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// setup headers
	auth := fmt.Sprintf("Bearer %s", accessToken)
	headers := map[string]string{
		"accept":        "application/json",
		"content-type":  "application/json",
		"authorization": auth,
	}

	// response model
	var successResp struct {
		JobID   string `json:"jobId"`
		Status  string `json:"status"`
		JobType string `json:"jobType"`
	}

	var errorResp struct {
		Message  string `json:"message"`
		Embedded struct {
			Errors []AirbyteError `json:"errors"`
		} `json:"_embedded"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &successResp,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call httputil
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		return err
	}

	if errorResp.Message != "" {
		return fmt.Errorf("external service failed to run job: %s", errorResp.Message)
	}

	if strings.ToLower(successResp.Status) != "running" {
		return errors.New("job run failed")
	}

	return nil
}

func createSalesForcePayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":    constants.AirByteSourceTypeSalesForce,
		"name":          sourceConfig.Name,
		"auth_type":     "Client",
		"client_id":     sourceConfig.ClientID,
		"clientSecret":  sourceConfig.ClientSecret,
		"refresh_token": sourceConfig.RefreshToken,
	}
	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createHubSpotPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	if sourceConfig.CredentialsTitle == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch sourceConfig.CredentialsTitle {
	case constants.AirByteHubSpotOAuth:
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeHubSpot,
			"credentials": map[string]any{
				"credentials_title": sourceConfig.CredentialsTitle,
				"client_id":         sourceConfig.ClientID,
				"client_secret":     sourceConfig.ClientSecret,
				"refresh_token":     sourceConfig.RefreshToken,
			},
		}
	case constants.AirByteHubSpotPrivateAppAuth:
		if sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeHubSpot,
			"credentials": map[string]any{
				"credentials_title": sourceConfig.CredentialsTitle,
				"access_token":      sourceConfig.AccessToken,
			},
		}
	default:
		return payload, appErrors.ErrUnsupportedFeature
	}

	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createPipeDrivePayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.APIToken == "" || sourceConfig.ReplicationStartDate == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":             constants.AirByteSourceTypePipeDrive,
		"api_token":              sourceConfig.APIToken,
		"replication_start_date": sourceConfig.ReplicationStartDate,
	}

	return payload, nil

}

func createZohoCRMPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" || sourceConfig.DCRegion == "" || sourceConfig.Environment == "" || sourceConfig.Edition == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":    constants.AirByteSourceTypeSalesForce,
		"dc_region":     sourceConfig.DCRegion,
		"environment":   sourceConfig.Environment,
		"edition":       sourceConfig.Edition,
		"client_id":     sourceConfig.ClientID,
		"clientSecret":  sourceConfig.ClientSecret,
		"refresh_token": sourceConfig.RefreshToken,
	}
	if sourceConfig.StartDateTime != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_datetime"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createMailgunPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.PrivateKey == "" || sourceConfig.DomainRegion == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":    constants.AirByteSourceTypeSalesForce,
		"private_key":   sourceConfig.PrivateKey,
		"domain_region": sourceConfig.DomainRegion,
	}
	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createPostmarkPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.ServerToken == "" || sourceConfig.AccountToken == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":               constants.AirByteSourceTypeSalesForce,
		"X-Postmark-Server-Token":  sourceConfig.ServerToken,
		"X-Postmark-Account-Token": sourceConfig.AccountToken,
	}

	return payload, nil

}
