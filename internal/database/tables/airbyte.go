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
