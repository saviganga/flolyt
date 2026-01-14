package database

import (
	"errors"

	appErrors "github.com/saviganga/flolyt/common/errors"
	"github.com/saviganga/flolyt/internal/database/tables"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}
func (d *GormRepository) FetchAirByteAccessToken() (tables.MTDocAirbyteAccessToken, error) {
	var accessToken tables.MTDocAirbyteAccessToken

	err := d.db.
		Table("public.mt_doc_airbyte_access_tokens").
		Select("id", "access_token", "expiry_date").
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		First(&accessToken).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return accessToken, appErrors.ErrRecordNotFound
		}
		return accessToken, err
	}

	return accessToken, nil
}

func (d *GormRepository) CreateAirByteAccessToken(accessToken tables.MTDocAirbyteAccessToken) (tables.MTDocAirbyteAccessToken, error) {

	err := d.db.Table("public.mt_doc_airbyte_access_tokens").Create(&accessToken).Error
	if err != nil {
		return accessToken, err
	}

	return accessToken, nil

}

func (d *GormRepository) UpdateAirByteAccessToken(
	fieldsToUpdate map[string]any,
) (tables.MTDocAirbyteAccessToken, error) {

	var accessToken tables.MTDocAirbyteAccessToken

	subQuery := d.db.
		Table("public.mt_doc_airbyte_access_tokens").
		Select("id").
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Limit(1)

	err := d.db.
		Model(&accessToken).
		Table("public.mt_doc_airbyte_access_tokens").
		Where("id = (?)", subQuery).
		Clauses(clause.Returning{}).
		Updates(fieldsToUpdate).
		Error

	if err != nil {
		return accessToken, err
	}

	return accessToken, nil
}

