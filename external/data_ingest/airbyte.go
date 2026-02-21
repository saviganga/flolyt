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
	case constants.AirByteSourceTypeMailChimp:
		payload, err = createMailchimpPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeMixpanel:
		payload, err = createMixpanelPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeDockerhub:
		payload, err = createDockerhubPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeSendgrid:
		payload, err = createSendgridPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeInstagram:
		payload, err = createInstagramPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeTwitter:
		payload, err = createTwitterPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeLinkedin:
		payload, err = createLinkedinPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeShopify:
		payload, err = createShopifyPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeGoogleSheets:
		payload, err = createGoogleSheetsPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeAmplitude:
		payload, err = createAmplitudePayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeGoogleAnalytics:
		payload, err = createGoogleAnalyticsPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeSnowflake:
		payload, err = createSnowflakePayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceTypeBigQuery:
		payload, err = createBigQueryPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourcePostgres:
		payload, err = createPostgresPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceMySQL:
		payload, err = createMySQLPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceMogoDB:
		payload, err = createMongoDBPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	case constants.AirByteSourceRedshift:
		payload, err = createRedshiftPayload(sourceConfig)
		if err != nil {
			return "", err
		}
	default:
		return "", appErrors.ErrUnsupportedFeature
	}

	fmt.Printf("payload: %s", payload)

	payload["name"] = sourceConfig.Name
	payload["workspaceId"] = a.workspaceID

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

type DiscoverResponse struct {
	Catalog struct {
		Streams []struct {
			Stream struct {
				Name               string   `json:"name"`
				SupportedSyncModes []string `json:"supportedSyncModes"`
				DefaultCursorField []string `json:"defaultCursorField"`
			} `json:"stream"`
		} `json:"streams"`
	} `json:"catalog"`
}

func (a *AirByte) DiscoverSchema(sourceID, accessToken string) (*DiscoverResponse, error) {

	fmt.Println("discover")

	url := fmt.Sprintf("%s/v1/sources/%s/discover_schema", a.baseURL, sourceID)

	req := map[string]string{"sourceId": sourceID}
	// var resp DiscoverResponse
	// err := c.post(ctx, "/api/v1/sources/discover_schema", req, &resp)
	// return &resp, err

	body, err := json.Marshal(req)
	if err != nil {
		return &DiscoverResponse{}, fmt.Errorf("failed to marshal token request payload: %w", err)
	}

	// setup headers
	auth := fmt.Sprintf("Bearer %s", accessToken)
	headers := map[string]string{
		"accept":        "application/json",
		"content-type":  "application/json",
		"authorization": auth,
	}

	// response model

	var discoverResponse struct {
		Catalog struct {
			Streams []struct {
				Stream struct {
					Name               string   `json:"name"`
					SupportedSyncModes []string `json:"supportedSyncModes"`
					DefaultCursorField []string `json:"defaultCursorField"`
				} `json:"stream"`
			} `json:"streams"`
		} `json:"catalog"`
	}

	// var successResp struct {
	// 	ConnectionID string `json:"connectionId"`
	// }

	var errorResp struct {
		Message  string `json:"message"`
		Embedded struct {
			Errors []AirbyteError `json:"errors"`
		} `json:"_embedded"`
	}

	apiResp := &httputil.RestAPIResponse{
		DecodeResponseBodyInto:      &discoverResponse,
		DecodeErrorResponseBodyInto: &errorResp,
	}

	// call httputil
	err = httputil.SendPostRequest(url, body, headers, apiResp)
	if err != nil {
		fmt.Println("errrrrrrrrrr")
		fmt.Println(err)
		return &DiscoverResponse{}, err
	}

	if errorResp.Message != "" {
		return &DiscoverResponse{}, fmt.Errorf("external service failed to create connection: %s", errorResp.Message)
	}

	// if successResp.ConnectionID == "" {
	// 	return &DiscoverResponse{}, errors.New("connectionID not returned")
	// }

	return (*DiscoverResponse)(&discoverResponse), nil
}

// DefaultStreamConfig returns a generic config for any stream
func DefaultStreamConfig(streamName string, selectedFields []string) map[string]interface{} {

	var fields []map[string][]string
	for _, f := range selectedFields {
		fields = append(fields, map[string][]string{
			"fieldPath": {f},
		})
	}

	return map[string]interface{}{
		"name":                  streamName,
		"syncMode":              "incremental_append",
		"selected":              true,
		"fieldSelectionEnabled": false, // Cloud does not allow field-level selection
		"cursorField":           []string{},
		"selectedFields":        fields,
	}
}

func (a *AirByte) CreateConnection(destinationID, accessToken string, connectionConfig CreatAirbyteConnectionConfig) (string, error) {
	fmt.Println("connection")
	// set up url
	url := fmt.Sprintf("%s/v1/connections", a.baseURL)

	// setup payload
	// payload := map[string]any{
	// 	"name":          connectionConfig.Name,
	// 	"sourceId":      connectionConfig.SourceID,
	// 	"destinationId": destinationID,

	// 	// "namespaceDefinition": "custom_format",
	// 	// "namespaceFormat":     "public",
	// 	// "prefix":              "sf_",

	// 	// "configurations": map[string]any{
	// 	// 	"streams": []any{
	// 	// 		map[string]any{
	// 	// 			"name":        "User",
	// 	// 			"syncMode":    "incremental_append",
	// 	// 			"cursorField": []string{"SystemModstamp"},
	// 	// 			"primaryKey":  [][]string{{"user_id", "company_id"}},
	// 	// 		},
	// 	// 	},
	// 	// },

	// 	// "schedule": map[string]any{
	// 	// 	"scheduleType": "manual",
	// 	// },
	// }

	// fmt.Println("about to discover")
	// discovered, err := a.DiscoverSchema(connectionConfig.SourceID, accessToken)
	// if err != nil {
	// 	return "", err
	// }

	// fmt.Printf("\n\n discovered\n : %s\n\n", discovered)

	var streamConfigs []map[string]interface{}
	for _, s := range connectionConfig.Streams {
		streamConfigs = append(streamConfigs, DefaultStreamConfig(s.Name, s.SelectedFields))
	}

	payload := map[string]interface{}{
		"name":                             connectionConfig.Name,
		"sourceId":                         connectionConfig.SourceID,
		"destinationId":                    destinationID,
		"namespaceDefinition":              "destination",
		"prefix":                           connectionConfig.Prefix,
		"nonBreakingSchemaUpdatesBehavior": "propagate_columns",
		"status":                           "active",
		"configurations": map[string]interface{}{
			"streams": streamConfigs,
		},
		"transformations": []map[string]string{
			{"type": "basic_normalization"},
		},
	}

	fmt.Println(payload)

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
		fmt.Println("errrrrrrrrrr")
		fmt.Println(err)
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
		"sourceType":    constants.AirByteSourceTypeZoroCRM,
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
		"sourceType":    constants.AirByteSourceTypeMailGun,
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
		"sourceType":               constants.AirByteSourceTypePostmarkApp,
		"X-Postmark-Server-Token":  sourceConfig.ServerToken,
		"X-Postmark-Account-Token": sourceConfig.AccountToken,
	}

	return payload, nil

}

func createMailchimpPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	if sourceConfig.AuthType == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch sourceConfig.AuthType {
	case constants.AirByteOAuth:
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeMailChimp,
			"credentials": map[string]any{
				"auth_type":     sourceConfig.AuthType,
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"access_token":  sourceConfig.AccessToken,
			},
		}
	case constants.AirByteMailchimpAPIKey:
		if sourceConfig.APIKey == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeMailChimp,
			"credentials": map[string]any{
				"auth_type": sourceConfig.AuthType,
				"apikey":    sourceConfig.APIKey,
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

func createMixpanelPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	if sourceConfig.OptionTitle == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch sourceConfig.OptionTitle {
	case constants.AirByteMixpanelProjectSecret:
		if sourceConfig.APISecret == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeMixpanel,
			"credentials": map[string]any{
				"option_title": sourceConfig.OptionTitle,
				"api_secret":   sourceConfig.APISecret,
			},
		}
	case constants.AirByteMixpanelServiceAccount:
		if sourceConfig.Username == "" || sourceConfig.PrivateKey == "" || sourceConfig.Secret == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeMixpanel,
			"credentials": map[string]any{
				"option_title": sourceConfig.OptionTitle,
				"username":     sourceConfig.Username,
				"secret":       sourceConfig.Secret,
				"projet_id":    sourceConfig.ProjectID,
			},
		}
	}

	return payload, nil

}

func createDockerhubPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Username == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":      constants.AirByteSourceTypeDockerhub,
		"docker_username": sourceConfig.Username,
	}

	return payload, nil

}

func createSendgridPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.APIKey == "" || sourceConfig.StartDate == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType": constants.AirByteSourceTypeSendgrid,
		"api_key":    sourceConfig.APIKey,
		"start_date": sourceConfig.StartDate,
	}

	return payload, nil

}

func createInstagramPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.AccessToken == "" || sourceConfig.StartDate == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":   constants.AirByteSourceTypeInstagram,
		"access_token": sourceConfig.AccessToken,
		"start_date":   sourceConfig.StartDate,
	}

	return payload, nil

}

func createTwitterPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.APIKey == "" || sourceConfig.Query == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType": constants.AirByteSourceTypeTwitter,
		"api_key":    sourceConfig.APIKey,
		"query":      sourceConfig.Query,
	}

	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	if sourceConfig.EndDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["end_date"] = sourceConfig.EndDate
	}

	return payload, nil

}

func createLinkedinPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.LinkedinOrganisationID == "" || sourceConfig.AuthMethod == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch strings.ToLower(sourceConfig.AuthMethod) {
	case strings.ToLower(constants.AirByteOAuth):
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeLinkedin,
			"org_id":     sourceConfig.LinkedinOrganisationID,
			"credentials": map[string]any{
				"auth_method":   "oAuth2.0",
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"refresh_token": sourceConfig.RefreshToken,
			},
		}
	case strings.ToLower(constants.AirByteAccessToken):
		if sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeLinkedin,
			"org_id":     sourceConfig.LinkedinOrganisationID,
			"credentials": map[string]any{
				"auth_method":  constants.AirByteAccessToken,
				"access_token": sourceConfig.AccessToken,
			},
		}
	}

	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	if sourceConfig.TimeGranularityType != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["time_granularity_type"] = sourceConfig.EndDate
	}

	return payload, nil

}

func createShopifyPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Shop == "" || sourceConfig.AuthMethod == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch strings.ToLower(sourceConfig.AuthMethod) {
	case strings.ToLower(constants.AirByteOAuth):
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":                 constants.AirByteSourceTypeShopify,
			"shop":                       sourceConfig.Shop,
			"bulk_window_in_days":        sourceConfig.BulkWindowInDays,
			"fetch_transactions_user_id": sourceConfig.FetchTeansactionsUserID,
			"job_product_variants_include_pres_prices": sourceConfig.JobProductVariantsIncludePresPrices,
			"job_termination_threshold":                sourceConfig.JobTerminationThreshold,
			"job_checkpoint_interval":                  sourceConfig.JobCheckpointInterval,
			"credentials": map[string]any{
				"auth_method":   "oAuth2.0",
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"access_token":  sourceConfig.AccessToken,
			},
		}
	case strings.ToLower(constants.AirByteAccessToken):
		if sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":                 constants.AirByteSourceTypeShopify,
			"shop":                       sourceConfig.Shop,
			"bulk_window_in_days":        sourceConfig.BulkWindowInDays,
			"fetch_transactions_user_id": sourceConfig.FetchTeansactionsUserID,
			"job_product_variants_include_pres_prices": sourceConfig.JobProductVariantsIncludePresPrices,
			"job_termination_threshold":                sourceConfig.JobTerminationThreshold,
			"job_checkpoint_interval":                  sourceConfig.JobCheckpointInterval,
			"credentials": map[string]any{
				"auth_method":  constants.AirByteAPIPassword,
				"api_password": sourceConfig.APIPassword,
			},
		}
	}

	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createGoogleSheetsPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.SpreadsheetID == "" || sourceConfig.AuthMethod == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch strings.ToLower(sourceConfig.AuthMethod) {
	case constants.AirByteClient:
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":       constants.AirByteSourceTypeGoogleSheets,
			"batch_size":       sourceConfig.BatchSize,
			"spreadsheet_id":   sourceConfig.SpreadsheetID,
			"names_conversion": sourceConfig.NamesConversion,
			"credentials": map[string]any{
				"auth_method":   constants.AirByteClient,
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"refresh_token": sourceConfig.RefreshToken,
			},
		}
	case constants.AirByteService:
		if sourceConfig.ServiceAccountInfo == nil {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":       constants.AirByteSourceTypeGoogleSheets,
			"batch_size":       sourceConfig.BatchSize,
			"spreadsheet_id":   sourceConfig.SpreadsheetID,
			"names_conversion": sourceConfig.NamesConversion,
			"credentials": map[string]any{
				"auth_method":          constants.AirByteService,
				"service_account_info": sourceConfig.ServiceAccountInfo,
			},
		}
	}

	if sourceConfig.StartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["start_date"] = sourceConfig.StartDate
	}

	return payload, nil

}

func createGoogleAnalyticsPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.PropertyIDs == nil || sourceConfig.AuthMethod == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch strings.ToLower(sourceConfig.AuthMethod) {
	case constants.AirByteClient:
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" || sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":                constants.AirByteSourceTypeGoogleAnalytics,
			"property_ids":              sourceConfig.PropertyIDs,
			"date_ranges_start_date":    sourceConfig.DateRangesStartDate,
			"window_in_days":            sourceConfig.WindowInDays,
			"lookback_window":           sourceConfig.LookbackWindow,
			"keep_empty_rows":           sourceConfig.KeepEmtyRows,
			"convert_conversions_event": sourceConfig.ConvertConverstionsEvent,
			"credentials": map[string]any{
				"auth_method":   constants.AirByteClient,
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"refresh_token": sourceConfig.RefreshToken,
				"access_token":  sourceConfig.AccessToken,
			},
		}
	case constants.AirByteService:
		if sourceConfig.CredentialsJSON == nil {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType":                constants.AirByteSourceTypeGoogleAnalytics,
			"property_ids":              sourceConfig.PropertyIDs,
			"keep_empty_rows":           sourceConfig.KeepEmtyRows,
			"convert_conversions_event": sourceConfig.ConvertConverstionsEvent,
			"credentials": map[string]any{
				"auth_method":      constants.AirByteService,
				"credentials_json": sourceConfig.CredentialsJSON,
			},
		}
	}

	if sourceConfig.DateRangesStartDate != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["date_ranges_start_date"] = sourceConfig.DateRangesStartDate
	}

	if sourceConfig.WindowInDays != 0 {
		configMap := payload["configuration"].(map[string]any)
		configMap["window_in_days"] = sourceConfig.WindowInDays
	}

	if sourceConfig.LookbackWindow != 0 {
		configMap := payload["configuration"].(map[string]any)
		configMap["lookback_window"] = sourceConfig.LookbackWindow
	}

	return payload, nil

}

func createAmplitudePayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.APIKey == "" || sourceConfig.SecretKey == "" || sourceConfig.StartDate == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType": constants.AirByteSourceTypeAmplitude,
		"api_key":    sourceConfig.APIKey,
		"secret_key": sourceConfig.SecretKey,
		"start_date": sourceConfig.StartDate,
	}

	if sourceConfig.DataRegion != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["data_region"] = sourceConfig.DataRegion
	}

	if sourceConfig.RequestTimeRange != 0 {
		configMap := payload["configuration"].(map[string]any)
		configMap["request_time_range"] = sourceConfig.EndDate
	}

	return payload, nil

}

func createSnowflakePayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Host == "" || sourceConfig.Role == "" || sourceConfig.Warehouse == "" || sourceConfig.Database == "" || sourceConfig.AuthType == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	switch strings.ToLower(sourceConfig.AuthMethod) {
	case constants.AirByteNewAirByteOauth:
		if sourceConfig.ClientID == "" || sourceConfig.ClientSecret == "" || sourceConfig.RefreshToken == "" || sourceConfig.AccessToken == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeSnowflake,
			"host":       sourceConfig.Host,
			"role":       sourceConfig.Role,
			"warehouse":  sourceConfig.Warehouse,
			"database":   sourceConfig.Database,
			"credentials": map[string]any{
				"auth_method":   constants.AirByteNewAirByteOauth,
				"client_id":     sourceConfig.ClientID,
				"client_secret": sourceConfig.ClientSecret,
				"refresh_token": sourceConfig.RefreshToken,
				"access_token":  sourceConfig.AccessToken,
			},
		}
	case constants.AirByteNewAirByteKeyPairAuth:
		if sourceConfig.Username == "" || sourceConfig.PrivateKey == "" || sourceConfig.PrivateKeyPassword == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeSnowflake,
			"host":       sourceConfig.Host,
			"role":       sourceConfig.Role,
			"warehouse":  sourceConfig.Warehouse,
			"database":   sourceConfig.Database,
			"credentials": map[string]any{
				"auth_method":          constants.AirByteNewAirByteKeyPairAuth,
				"username":             sourceConfig.Username,
				"private_key":          sourceConfig.PrivateKey,
				"private_key_password": sourceConfig.PrivateKeyPassword,
			},
		}
	case constants.AirByteNewAirByteUsernamePassword:
		if sourceConfig.Username == "" || sourceConfig.Password == "" {
			return payload, appErrors.ErrMissingRequiredField
		}
		payload["configuration"] = map[string]any{
			"sourceType": constants.AirByteSourceTypeSnowflake,
			"host":       sourceConfig.Host,
			"role":       sourceConfig.Role,
			"warehouse":  sourceConfig.Warehouse,
			"database":   sourceConfig.Database,
			"credentials": map[string]any{
				"auth_method":          constants.AirByteNewAirByteKeyPairAuth,
				"username":             sourceConfig.Username,
				"private_key":          sourceConfig.PrivateKey,
				"private_key_password": sourceConfig.PrivateKeyPassword,
			},
		}

	}

	if sourceConfig.Schema != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["schema"] = sourceConfig.DateRangesStartDate
	}

	if sourceConfig.JDBCURLParams != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["jdbc_url_params"] = sourceConfig.WindowInDays
	}

	return payload, nil

}

func createBigQueryPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.ProjectID == "" || sourceConfig.CredentialsJSON == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":       constants.AirByteSourceTypeBigQuery,
		"project_id":       sourceConfig.Host,
		"credentials_json": sourceConfig.CredentialsJSON,
	}

	if sourceConfig.DatasetID != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["dataset_id"] = sourceConfig.DatasetID
	}

	return payload, nil

}

func createPostgresPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Host == "" || sourceConfig.Database == "" || sourceConfig.Username == "" || sourceConfig.Port == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType": constants.AirByteSourcePostgres,
		"host":       sourceConfig.Host,
		"port":       sourceConfig.Port,
		"database":   sourceConfig.Database,
		"username":   sourceConfig.Username,
	}

	if sourceConfig.Schemas != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["schemas"] = sourceConfig.Schemas
	}

	if sourceConfig.Password != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["password"] = sourceConfig.Password
	}

	if sourceConfig.JDBCURLParams != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["jdbc_url_params"] = sourceConfig.JDBCURLParams
	}

	if sourceConfig.SSLMode != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["ssl_mode"] = sourceConfig.SSLMode
	}

	if sourceConfig.ReplicationMethod != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["replication_method"] = sourceConfig.ReplicationMethod
	}

	if sourceConfig.TunnelMethod != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["tunnel_method"] = sourceConfig.TunnelMethod
	}

	return payload, nil

}

func createMySQLPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Host == "" || sourceConfig.Database == "" || sourceConfig.Username == "" || sourceConfig.Port == nil || sourceConfig.ReplicationMethod == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":         constants.AirByteSourceMySQL,
		"host":               sourceConfig.Host,
		"port":               sourceConfig.Port,
		"database":           sourceConfig.Database,
		"username":           sourceConfig.Username,
		"replication_method": sourceConfig.ReplicationMethod,
	}

	if sourceConfig.Schemas != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["schemas"] = sourceConfig.Schemas
	}

	if sourceConfig.Password != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["password"] = sourceConfig.Password
	}

	if sourceConfig.JDBCURLParams != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["jdbc_url_params"] = sourceConfig.JDBCURLParams
	}

	if sourceConfig.SSLMode != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["ssl_mode"] = sourceConfig.SSLMode
	}

	if sourceConfig.SSL != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["ssl"] = sourceConfig.SSL
	}

	if sourceConfig.TunnelMethod != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["tunnel_method"] = sourceConfig.DatasetID
	}

	return payload, nil

}

func createMongoDBPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.DatabaseConfig == nil {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType":      constants.AirByteSourceMogoDB,
		"database_config": sourceConfig.DatabaseConfig,
	}

	if sourceConfig.InitialWaitingSeconds != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["initial_waiting_seconds"] = sourceConfig.InitialWaitingSeconds
	}

	if sourceConfig.QueueSize != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["queue_size"] = sourceConfig.QueueSize
	}

	if sourceConfig.DiscoverSampleSize != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["discover_sample_size"] = sourceConfig.DiscoverSampleSize
	}

	if sourceConfig.InvalidCDCCursorPositionBehavior != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["invalid_cdc_cursor_position_behavior"] = sourceConfig.InvalidCDCCursorPositionBehavior
	}

	if sourceConfig.UpdateCaptureMode != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["update_capture_mode"] = sourceConfig.UpdateCaptureMode
	}

	if sourceConfig.InitialLoadTimeoutHours != nil {
		configMap := payload["configuration"].(map[string]any)
		configMap["initial_load_timeout_hours"] = sourceConfig.InitialLoadTimeoutHours
	}

	return payload, nil

}

func createRedshiftPayload(sourceConfig CreateAirByteSourceConfig) (map[string]any, error) {
	payload := make(map[string]any)

	// handle the compulsory fields
	if sourceConfig.Host == "" || sourceConfig.Database == "" || sourceConfig.Username == "" || sourceConfig.Port == nil || sourceConfig.Password == "" {
		return payload, appErrors.ErrMissingRequiredField
	}

	payload["configuration"] = map[string]any{
		"sourceType": constants.AirByteSourceRedshift,
		"host":       sourceConfig.Host,
		"port":       sourceConfig.Port,
		"database":   sourceConfig.Database,
		"schemas":    sourceConfig.Schemas,
		"username":   sourceConfig.Username,
		"password":   sourceConfig.Password,
	}

	if sourceConfig.JDBCURLParams != "" {
		configMap := payload["configuration"].(map[string]any)
		configMap["jdbc_url_params"] = sourceConfig.JDBCURLParams
	}

	return payload, nil

}
