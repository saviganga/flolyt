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

func (d *GormRepository) FetchOrganisationSourceBySourceType(organisationID, sourceType string) (tables.MTDocAirByteOrganisationSources, error) {
	var orgSource tables.MTDocAirByteOrganisationSources

	err := d.db.Table("mt_doc_airbyte_organisation_sources").Where("organisation_id = ? AND source_type = ? AND deleted_at IS NULL", organisationID, sourceType).First(&orgSource).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orgSource, appErrors.ErrRecordNotFound
		}
		return orgSource, appErrors.ErrInternalServer
	}

	return orgSource, nil
}

func (d *GormRepository) CreateOrganisationSource(source tables.MTDocAirByteOrganisationSources) (tables.MTDocAirByteOrganisationSources, error) {

	err := d.db.Table("mt_doc_airbyte_organisation_sources").Create(&source).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrRecordAlreadyExists
		}
		return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrInternalServer
	}

	return source, nil

}

func (d *GormRepository) CreateDestination(destination tables.MTDocAirByteDestinations) (tables.MTDocAirByteDestinations, error) {
	err := d.db.Table("mt_doc_airbyte_destinations").Create(&destination).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return tables.MTDocAirByteDestinations{}, appErrors.ErrRecordAlreadyExists
		}
		return tables.MTDocAirByteDestinations{}, appErrors.ErrInternalServer
	}

	return destination, nil
}

func (d *GormRepository) FetchDestinationByName(destinationName string) (tables.MTDocAirByteDestinations, error) {

	var destination tables.MTDocAirByteDestinations

	err := d.db.Table("mt_doc_airbyte_destinations").Where("name = ? AND deleted_at IS NULL", destinationName).First(&destination).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return destination, appErrors.ErrRecordNotFound
		}
		return destination, appErrors.ErrInternalServer
	}

	return destination, nil

}

func (d *GormRepository) CreateOrganisationConnection(connection tables.MTDocAirByteOrganisationConnections) (tables.MTDocAirByteOrganisationConnections, error) {

	err := d.db.Table("mt_doc_airbyte_destinations").Create(&connection).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return tables.MTDocAirByteOrganisationConnections{}, appErrors.ErrRecordAlreadyExists
		}
		return tables.MTDocAirByteOrganisationConnections{}, appErrors.ErrInternalServer
	}

	return connection, nil
}

func (d *GormRepository) FetchConnectionByID(organisationID, connectionID string) (tables.MTDocAirByteOrganisationConnections, error) {
	var connection tables.MTDocAirByteOrganisationConnections
	err := d.db.Table("mt_doc_airbyte_organisation_connections").Where("organisation_id = ? AND id = ? AND deleted_at IS NULL", organisationID, connectionID).First(&connection).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return connection, appErrors.ErrRecordNotFound
		}
		return connection, appErrors.ErrInternalServer
	}

	return connection, nil
}
