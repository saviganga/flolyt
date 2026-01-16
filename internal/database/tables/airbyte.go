package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MTDocAirbyteAccessToken struct {
	ID          string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	AccessToken string         `gorm:"type:text;not null" json:"access_token"`
	ExpiryDate  time.Time      `gorm:"type:timestamptz" json:"expiry_date"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz;default:now();autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (r *MTDocAirbyteAccessToken) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New().String()
	return nil
}

type MTDocAirByteOrganisationSources struct {
	ID             string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OrganisationID string         `gorm:"type:varchar(150);not null;index:idx_org_source_type"`
	SourceType     string         `gorm:"type:varchar(50);not null;index:idx_org_source_type"`
	SourceID       string         `gorm:"type:varchar(150);not null" json:"source_id"`
	Name           string         `gorm:"type:varchar(50);not null" json:"name"`
	CreatedAt      time.Time      `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"type:timestamptz;default:now();autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (r *MTDocAirByteOrganisationSources) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New().String()
	return nil
}

type MTDocAirByteDestinations struct {
	ID              string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	DestinationType string         `gorm:"type:varchar(50);not null" json:"destination_type"`
	DestinationID   string         `gorm:"type:varchar(150);not null" json:"destination_id"`
	Name            string         `gorm:"type:varchar(50);not null" json:"name"`
	CreatedAt       time.Time      `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"type:timestamptz;default:now();autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (r *MTDocAirByteDestinations) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New().String()
	return nil
}

type MTDocAirByteOrganisationConnections struct {
	ID             string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	OrganisationID string         `gorm:"type:varchar(150);not null;index:idx_org_source_type"`
	ConnectionID   string         `gorm:"type:varchar(150);not null" json:"connection_id"`
	DestinationID  string         `gorm:"type:varchar(150);not null" json:"destination_id"`
	SourceID       string         `gorm:"type:varchar(150);not null" json:"source_id"`
	Name           string         `gorm:"type:varchar(50);not null" json:"name"`
	CreatedAt      time.Time      `gorm:"type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"type:timestamptz;default:now();autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (r *MTDocAirByteOrganisationConnections) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New().String()
	return nil
}
