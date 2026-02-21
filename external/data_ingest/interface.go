package dataingest

import (
	"time"

	"github.com/saviganga/flolyt/api/v1/dto"
)

type AirbyteError struct {
	Message string `json:"message"`
}

type CreateAirByteSourceConfig struct {
	Name                   string     `json:"name"`
	ClientID               string     `json:"client_id"`
	ClientSecret           string     `json:"client_secret"`
	RefreshToken           string     `json:"refresh_token"`
	CredentialsTitle       string     `json:"credentials_title"`
	AccessToken            string     `json:"access_token"`
	StartDate              *time.Time `json:"start_date"`
	APIToken               string     `json:"api_token"`
	ReplicationStartDate   string     `json:"replication_start_date"`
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
	ServiceAccountInfo map[string]any `json:"aervice_account_info"`

	DataRegion       string `json:"data_region"`
	RequestTimeRange int    `json:"request_time_range"`
	SecretKey        string `json:"secret_key"`

	PropertyIDs              []string       `json:"property_ids"`
	DateRangesStartDate      *time.Time     `json:"date_ranges_start_date"`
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
	DatasetID          string `json:"dataset_id"`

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

type CreateAirByteDestinationConfig struct {
	Name        string `json:"name"`
	WorkspaceID string `json:"workspace_id"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Database    string `json:"database"`
	Schema      string `json:"schema"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

type CreatAirbyteConnectionConfig struct {
	Name     string `json:"name"`
	SourceID string `json:"source_id"`
	Streams   []dto.StreamRequest
	Prefix    string
	Namespace string
}

type DataIngestProvider interface {
	GetAccessToken() (string, error)
	CreateSource(sourceType, accessToken string, sourceConfig CreateAirByteSourceConfig) (string, error)
	CreateDestination(destinationType, accessToken string, destinationConfig CreateAirByteDestinationConfig) (string, error)
	CreateConnection(destinationID, accessToken string, connectionConfig CreatAirbyteConnectionConfig) (string, error)
	TriggerSync(connectionID, accessToken string) error
}
