package dto

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
)

type CreateDestinationPayload struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Database    string `json:"database"`
	Schema      string `json:"schema"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

type CreateOrganisationSourcePayload struct {
	OrganisationID         string     `json:"organisation_id" validate:"required"`
	SourceType             string     `json:"source_type" validate:"required"`
	Name                   string     `json:"name" validate:"required"`
	ClientID               string     `json:"client_id"`
	ClientSecret           string     `json:"client_secret"`
	RefreshToken           string     `json:"refresh_token"`
	CredentialsTitle       string     `json:"credentials_title"`
	AccessToken            string     `json:"access_token"`
	APIToken               string     `json:"api_token"`
	ReplicationStartDate   string     `json:"replication_start_date"`
	StartDate              *time.Time `json:"start_date"`
	DCRegion               string     `json:"dc_region"`
	Environment            string     `json:"environment"`
	StartDateTime          *time.Time `json:"start_datetime"`
	Edition                string     `json:"edition"`
	PrivateKey             string     `json:"private_key"`
	DomainRegion           string     `json:"domain_region"`
	AccountToken           string     `json:"account_token"`
	ServerToken            string     `json:"server_token"`
	AuthType               string     `json:"auth_type"`
	APIKey                 string     `json:"api_key"`
	OptionTitle            string     `json:"option_title"`
	APISecret              string     `json:"api_secret"`
	Username               string     `json:"username"`
	Secret                 string     `json:"secret"`
	ProjectID              string     `json:"project_id"`
	Query                  string     `json:"query"`
	EndDate                *time.Time `json:"end_date"`
	LinkedinOrganisationID string     `json:"org_id"`
	TimeGranularityType    string     `json:"time_granularity_type"`
	AuthMethod             string     `json:"auth_method"`

	Shop                                string `json:"shop"`
	BulkWindowInDays                    int    `json:"bulk_window_in_days"`
	FetchTeansactionsUserID             bool   `json:"fetch_transactions_user_id"`
	JobProductVariantsIncludePresPrices bool   `json:"job_product_variants_include_pres_prices"`
	JobTerminationThreshold             int    `json:"job_termination_threshold"`
	JobCheckpointInterval               int    `json:"job_checkpoint_interval"`
	APIPassword                         string `json:"api_password"`

	BatchSize          int            `json:"batch_size"`
	SpreadsheetID      string         `json:"spreadsheet_id"`
	NamesConversion    bool           `json:"names_conversion"`
	ServiceAccountInfo map[string]any `json:"service_account_info"`

	DataRegion       string `json:"data_region"`
	RequestTimeRange int    `json:"request_time_range"`
	SecretKey        string `json:"secret_key"`

	PropertyIDs              []string       `json:"property_ids"`
	DateRangesStartDate      time.Time      `json:"date_ranges_start_date"`
	WindowInDays             int            `json:"window_in_days"`
	LookbackWindow           int            `json:"lookback_window"`
	KeepEmtyRows             bool           `json:"keep_empty_rows"`
	ConvertConverstionsEvent bool           `json:"convert_converstions_event"`
	CredentialsJSON          map[string]any `json:"credentials_json"`

	Host               string `json:"host"`
	Role               string `json:"role"`
	Warehouse          string `json:"warehouse"`
	Database           string `json:"database"`
	Schema             string `json:"schema"`
	JDBCURLParams      string `json:"jdbc_url_params"`
	PrivateKeyPassword string `json:"private_key_password"`
	Password           string `json:"password"`

	DatasetID string `json:"dataset_id"`

	Schemas           []string       `json:"schemas"`
	SSLMode           map[string]any `json:"ssl_mode"`
	ReplicationMethod map[string]any `json:"replication_method"`
	TunnelMethod      map[string]any `json:"tunnel_method"`
	Port              *int           `json:"port"`
	SSL               string         `json:"ssl"`

	ClusterType                      string         `json:"cluster_type"`
	ConnectionString                 string         `json:"connection_string"`
	AuthSource                       string         `json:"auth_source"`
	SchemaEnforced                   bool           `json:"schema_forced"`
	InitialWaitingSeconds            *int           `json:"initial_waiting_seconds"`
	QueueSize                        *int           `json:"queue_size"`
	DiscoverSampleSize               *int           `json:"discover_sample_size"`
	InvalidCDCCursorPositionBehavior string         `json:"invalid_cdc_cursor_position_behavior"`
	UpdateCaptureMode                string         `json:"update_capture_mode"`
	InitialLoadTimeoutHours          *int           `json:"initial_load_timeout_hours"`
	DatabaseConfig                   map[string]any `json:"database_config"`
}

type OrganisationSourceFilter struct {
	PageNumber     int       `query:"page"`
	PageSize       int       `query:"pageSize"`
	SortBy         string    `query:"sortBy"`
	Start          time.Time `query:"startDate"`
	End            time.Time `query:"endDate"`
	ID             string    `query:"id"`
	OrganisationID string    `query:"organisation_id"`
	SourceType     string    `query:"source_type"`
	SourceID       string    `query:"source_id"`
	Name           string    `query:"name"`
}

type OrganisationConnectionFilter struct {
	PageNumber     int       `query:"page"`
	PageSize       int       `query:"pageSize"`
	SortBy         string    `query:"sortBy"`
	Start          time.Time `query:"startDate"`
	End            time.Time `query:"endDate"`
	ID             string    `query:"id"`
	OrganisationID string    `query:"organisation_id"`
	DestinationID  string    `query:"destination_id"`
	ConnectionID   string    `query:"connection_id"`
	SourceID       string    `query:"source_id"`
	Name           string    `query:"name"`
}

type DestinationFilter struct {
	PageNumber      int       `query:"page"`
	PageSize        int       `query:"pageSize"`
	SortBy          string    `query:"sortBy"`
	Start           time.Time `query:"startDate"`
	End             time.Time `query:"endDate"`
	ID              string    `query:"id"`
	DestinationType string    `query:"destination_type"`
	DestinationID   string    `query:"destination_id"`
	Name            string    `query:"name"`
}

type StreamRequest struct {
	Name           string
	SelectedFields []string
	Incremental    bool
}

type CreateOrganisationConnectionPayload struct {
	OrganisationID string `json:"organisation_id" validate:"required"`
	SourceType     string `json:"source_name" validate:"required"`
	Name           string `json:"name" validate:"required"`
	Streams        []StreamRequest
	Prefix         string
	Namespace      string
}

type TriggerConnectionSyncPayload struct {
	OrganisationID string `json:"organisation_id" validate:"required"`
	ConnectionID   string `json:"connection_id" validate:"required"`
}

type GenericPaginatedResponse struct {
	Data        interface{} `json:"data"`
	TotalItems  int         `json:"total_items"`
	TotalPages  int         `json:"total_pages"`
	CurrentPage int         `json:"current_page"`
}

func ToMap(filter interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	v := reflect.ValueOf(filter)
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		queryTag := field.Tag.Get("query")
		if queryTag == "" {
			continue
		}

		value := v.Field(i).Interface()

		if timeVal, ok := value.(time.Time); ok {
			if !timeVal.IsZero() { // Only include if set
				var key string
				switch queryTag {
				case "startDate":
					key = "start"
				case "endDate":
					key = "end"
				default:
					key = queryTag
				}
				result[key] = timeVal.Format("2006-01-02")
			}
			continue
		}

		// handle normal values
		if value != "" && value != 0 {
			result[queryTag] = value
		}
	}

	return result
}

func ValidationErrorToText(err error) string {
	if err == nil {
		return ""
	}

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrors {
			switch fieldErr.Tag() {
			case "required":
				return fmt.Sprintf("%s is required", fieldErr.Field())
			case "len":
				return fmt.Sprintf("%s must be exactly %s characters long", fieldErr.Field(), fieldErr.Param())
			case "numeric":
				return fmt.Sprintf("%s must contain only numbers", fieldErr.Field())
			default:
				return fmt.Sprintf("Invalid input for %s", fieldErr.Field())
			}
		}
	}
	return "Invalid request"
}

func IsStringField(field string) bool {
	stringFields := map[string]bool{
		"medium":              true,
		"reason":              true,
		"status":              true,
		"value":               true,
		"first_name":          true,
		"middle_name":         true,
		"last_name":           true,
		"phone_number":        true,
		"gender":              true,
		"address":             true,
		"face_auth_completed": true,
		"type":                true,
		"system_device_id":    true,
		"registration_medium": true,
		"functional_id_name":  true,
		"title":               true,
		"message":             true,
		"action":              true,
		"verification_method": true,
		"narration":           true,
	}

	return stringFields[field]
}

func ParseQueryParams[T any](r *http.Request) (T, error) {
	var filter T
	v := reflect.ValueOf(&filter).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		queryTag := field.Tag.Get("query")
		if queryTag == "" {
			continue
		}

		queryValue := r.URL.Query().Get(queryTag)
		if queryValue == "" {
			continue
		}

		fieldValue := v.Field(i)
		switch field.Type.Kind() {
		case reflect.Int:
			intVal, err := strconv.Atoi(queryValue)
			if err != nil {
				return filter, errors.New(queryTag + " must be an integer")
			}
			fieldValue.SetInt(int64(intVal))

		case reflect.String:
			fieldValue.SetString(queryValue)

		case reflect.Struct:
			if field.Type == reflect.TypeOf(time.Time{}) {
				parsedTime, err := time.Parse("2006-01-02", queryValue)
				if err != nil {
					return filter, errors.New(queryTag + " must be in YYYY-MM-DD format")
				}
				fieldValue.Set(reflect.ValueOf(parsedTime))
			}

		default:
			return filter, errors.New(queryTag + " invalid type")
		}
	}

	return filter, nil
}
