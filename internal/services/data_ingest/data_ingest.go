package dataingest

import (
	"errors"
	"fmt"
	"time"

	appErrors "github.com/saviganga/flolyt/common/errors"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/database/tables"
	"github.com/saviganga/flolyt/internal/logger"
)

type DataIngestService struct {
	log                logger.Logger
	repo               database.Repository
	dataIngestProvider dataIngestProvider.DataIngestProvider
}

func NewDataIngestService(log logger.Logger, repo database.Repository, dataIngestProvider dataIngestProvider.DataIngestProvider) *DataIngestService {
	return &DataIngestService{
		log:                log,
		repo:               repo,
		dataIngestProvider: dataIngestProvider,
	}
}

func (d *DataIngestService) FetchAccessToken() (accessToken tables.MTDocAirbyteAccessToken, err error) {
	accessToken, err = d.repo.FetchAirByteAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch airbyte access token: %w", err), logger.ComponentDatabase, "")
		if errors.Is(err, appErrors.ErrInternalServer) {
			return accessToken, &appErrors.PublicError{
				Message: "server error",
				Err: appErrors.ErrRecordNotFound,
				Code: 500,
			}
		}
		if errors.Is(err, appErrors.ErrRecordNotFound) {
			return accessToken, &appErrors.PublicError{
				Message: "record not found",
				Err: appErrors.ErrRecordNotFound,
				Code: 400,
			}
		}
		return accessToken, appErrors.ErrGeneric
	}

	if time.Now().After(accessToken.ExpiryDate) {
		d.log.Error(fmt.Errorf("access token expired: %w", err), logger.ComponentAirByteService, "")
		newAccessTokenString, newAccessTokenStringErr := d.dataIngestProvider.GetAccessToken()
		if newAccessTokenStringErr != nil {
			d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
			return accessToken, appErrors.ErrGenericErr
		}
		newExpiry := time.Now().Add(15 * time.Minute)
		accessToken.AccessToken = newAccessTokenString
		accessToken.ExpiryDate = newExpiry
		t := newExpiry.Format(time.RFC3339)
		fieldsToUpdate := map[string]any{
			"access_token": newAccessTokenString,
			"expiry_date":  t,
		}
		_, err = d.repo.UpdateAirByteAccessToken(fieldsToUpdate)
		if err != nil {
			d.log.Error(fmt.Errorf("failed to update airbyte access token: %w", err), logger.ComponentDatabase, "")
			return accessToken, appErrors.ErrGenericErr
		}
	}

	return accessToken, nil
}

func (d *DataIngestService) CreateAccessToken() (accessToken tables.MTDocAirbyteAccessToken, err error) {

	accessTokenString, err := d.dataIngestProvider.GetAccessToken()
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
		return accessToken, appErrors.ErrGenericErr
	}

	accessToken.AccessToken = accessTokenString
	accessToken.ExpiryDate = time.Now().Add(15 * time.Minute)

	accessToken, err = d.repo.CreateAirByteAccessToken(accessToken)
	if err != nil {
		d.log.Error(fmt.Errorf("failed to fetch new airbyte access token: %w", err), logger.ComponentAirByteService, "")
		return accessToken, appErrors.ErrGenericErr
	}

	return accessToken, err

}
