package dataingest

import (
	"time"
)

type AirbyteError struct {
	Message string `json:"message"`
}

type CreateAirByteSourceConfig struct {
	Name         string     `json:"name"`
	ClientID     string     `json:"client_id"`
	ClientSecret string     `json:"client_secret"`
	RefreshToken string     `json:"refresh_token"`
	StartDate    *time.Time `json:"start_date"`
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
}

type DataIngestProvider interface {
	GetAccessToken() (string, error)
	CreateSource(sourceType, accessToken string, sourceConfig CreateAirByteSourceConfig) (string, error)
	CreateDestination(destinationType, accessToken string, destinationConfig CreateAirByteDestinationConfig) (string, error)
	CreateConnection(destinationID, accessToken string, connectionConfig CreatAirbyteConnectionConfig) (string, error)
	TriggerSync(connectionID, accessToken string) error
}
