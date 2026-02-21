package database

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/saviganga/flolyt/api/v1/dto"
	appErrors "github.com/saviganga/flolyt/common/errors"
	analyticsSerializer "github.com/saviganga/flolyt/internal/database/serializers/analytics"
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

func (d *GormRepository) FetchOrganisationSourceBySourceName(organisationID, sourceType string) (tables.MTDocAirByteOrganisationSources, error) {
	var orgSource tables.MTDocAirByteOrganisationSources

	err := d.db.Table("mt_doc_airbyte_organisation_sources").Where("organisation_id = ? AND lower(name) = ? AND deleted_at IS NULL", organisationID, strings.ToLower(sourceType)).First(&orgSource).Error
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

func (d *GormRepository) FetchOrganisationSources(companyID string, page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteOrganisationSources, PaginationData, error) {

	var paginationData PaginationData
	var orgSources []tables.MTDocAirByteOrganisationSources
	filters["deleted_at"] = nil
	filters["organisation_id"] = companyID

	fields := []string{
		"mt_doc_airbyte_organisation_sources.id",
		"mt_doc_airbyte_organisation_sources.organisation_id",
		"mt_doc_airbyte_organisation_sources.source_id",
		"mt_doc_airbyte_organisation_sources.source_type",
		"mt_doc_airbyte_organisation_sources.name",
		"mt_doc_airbyte_organisation_sources.created_at",
		"mt_doc_airbyte_organisation_sources.updated_at",
	}

	paginatedSources, err := d.getPaginatedAndFilteredData("mt_doc_airbyte_organisation_sources", &orgSources, pageSize, page, sortBy, filters, nil, nil, nil, fields)
	if err != nil {
		return nil, paginationData, fmt.Errorf("unable to fetch organisation sources: %s", err)
	}

	sourcesList, ok := paginatedSources.Data.([]tables.MTDocAirByteOrganisationSources)
	if !ok {
		return nil, paginationData, errors.New("unable to fetch sources")
	}

	paginationData.TotalPages = paginatedSources.TotalPages
	paginationData.TotalItems = int(paginatedSources.Total)
	paginationData.CurrentPage = paginatedSources.Page

	return sourcesList, paginationData, nil

	// err := d.db.Table("mt_doc_airbyte_organisation_sources").Where("organisation_id = ?", companyID).Find(&orgSources).Error
	// if err != nil {
	// 	// if errors.Is(err, gorm.ErrDuplicatedKey) {
	// 	// 	return tables.MTDocAirByteOrganisationSources{}, appErrors.ErrRecordAlreadyExists
	// 	// }
	// 	return []tables.MTDocAirByteOrganisationSources{}, appErrors.ErrInternalServer
	// }

	// return orgSources, nil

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

func (d *GormRepository) FetchDestinations(page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteDestinations, PaginationData, error) {

	var paginationData PaginationData
	var destinations []tables.MTDocAirByteDestinations
	filters["deleted_at"] = nil

	fields := []string{
		"mt_doc_airbyte_destinations.id",
		"mt_doc_airbyte_destinations.destination_type",
		"mt_doc_airbyte_destinations.destination_id",
		"mt_doc_airbyte_destinations.name",
		"mt_doc_airbyte_destinations.created_at",
		"mt_doc_airbyte_destinations.updated_at",
	}

	paginatedDestinations, err := d.getPaginatedAndFilteredData("mt_doc_airbyte_destinations", &destinations, pageSize, page, sortBy, filters, nil, nil, nil, fields)
	if err != nil {
		return nil, paginationData, fmt.Errorf("unable to fetch destinations: %s", err)
	}

	destinationsList, ok := paginatedDestinations.Data.([]tables.MTDocAirByteDestinations)
	if !ok {
		return nil, paginationData, errors.New("unable to fetch destinations")
	}

	paginationData.TotalPages = paginatedDestinations.TotalPages
	paginationData.TotalItems = int(paginatedDestinations.Total)
	paginationData.CurrentPage = paginatedDestinations.Page

	return destinationsList, paginationData, nil

}

// func (d *GormRepository) FetchDestinations() ([]tables.MTDocAirByteDestinations, error) {
// 	var destinations []tables.MTDocAirByteDestinations
// 	err := d.db.Table("mt_doc_airbyte_destinations").Find(&destinations).Error
// 	if err != nil {
// 		// if errors.Is(err, gorm.ErrDuplicatedKey) {
// 		// 	return tables.MTDocAirByteDestinations{}, appErrors.ErrRecordAlreadyExists
// 		// }
// 		return []tables.MTDocAirByteDestinations{}, appErrors.ErrInternalServer
// 	}

// 	return destinations, nil
// }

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

func (d *GormRepository) FetchOrgConnections(companyID string, page, pageSize int, sortBy string, filters map[string]any) ([]tables.MTDocAirByteOrganisationConnections, PaginationData, error) {

	var paginationData PaginationData
	var connections []tables.MTDocAirByteOrganisationConnections
	filters["deleted_at"] = nil
	filters["organisation_id"] = companyID

	fields := []string{
		"mt_doc_airbyte_organisation_connections.id",
		"mt_doc_airbyte_organisation_connections.organisation_id",
		"mt_doc_airbyte_organisation_connections.connection_id",
		"mt_doc_airbyte_organisation_connections.source_id",
		"mt_doc_airbyte_organisation_connections.destination_id",
		"mt_doc_airbyte_organisation_connections.name",
		"mt_doc_airbyte_organisation_connections.created_at",
		"mt_doc_airbyte_organisation_connections.updated_at",
	}

	paginatedConnections, err := d.getPaginatedAndFilteredData("mt_doc_airbyte_organisation_connections", &connections, pageSize, page, sortBy, filters, nil, nil, nil, fields)
	if err != nil {
		return nil, paginationData, fmt.Errorf("unable to fetch connections: %s", err)
	}

	connectionsList, ok := paginatedConnections.Data.([]tables.MTDocAirByteOrganisationConnections)
	if !ok {
		return nil, paginationData, errors.New("unable to fetch connections")
	}

	paginationData.TotalPages = paginatedConnections.TotalPages
	paginationData.TotalItems = int(paginatedConnections.Total)
	paginationData.CurrentPage = paginatedConnections.Page

	return connectionsList, paginationData, nil

}

func (d *GormRepository) FetchActiveUsers(companyID string, month time.Time) (analyticsSerializer.ActiveUsersCount, error) {
	var result analyticsSerializer.ActiveUsersCount
	var count int64

	// Define month range
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	end := start.AddDate(0, 1, 0) // first day of next month

	// SQL query: count unique users appearing in at least one campaign
	err := d.db.Raw(`
		SELECT COUNT(DISTINCT user_id) AS active_users
		FROM (
			SELECT jsonb_array_elements_text(data->'CustomerIds') AS user_id
			FROM campaigns.mt_doc_campaign
			WHERE data->>'CompanyId' = ?
			  AND (data->>'DateCreated')::date >= ?
			  AND (data->>'DateCreated')::date < ?
		) AS sub
	`, companyID, start, end).Scan(&count).Error

	if err != nil {
		return result, fmt.Errorf("unable to fetch active users: %w", err)
	}

	result.ActiveUsers = count
	return result, nil
}

func (d *GormRepository) FetchStalledActivationCount() (analyticsSerializer.StalledActivationCount, error) {

	var stalledActivations int64
	var serializedStalledActivations analyticsSerializer.StalledActivationCount

	err := d.db.Debug().Table("users.mt_doc_userregistration").Where("coalesce(data->'Status'->>'Value', '') <> ?", "Confirmed").Count(&stalledActivations).Error
	if err != nil {
		return serializedStalledActivations, fmt.Errorf("unable to fetch stalled registration count: %w", err)
	}

	serializedStalledActivations.StalledActivations = stalledActivations
	return serializedStalledActivations, err
}

func (d *GormRepository) FetchCompanyStalledActivationUsers(companyID string) (analyticsSerializer.InactiveUsersCount, error) {

	var inactiveUserCount int64
	var serializedInactiveUserCount analyticsSerializer.InactiveUsersCount

	err := d.db.Debug().Table("users.mt_doc_user").Where("(data->>'IsActive')::boolean = ? AND data->>'CompanyId' = ?", false, companyID).Count(&inactiveUserCount).Error
	if err != nil {
		return serializedInactiveUserCount, fmt.Errorf("unable to fetch stalled registration count: %w", err)
	}

	serializedInactiveUserCount.InactiveUsers = inactiveUserCount
	return serializedInactiveUserCount, nil

}

func (d *GormRepository) FetchPredictiveLifecycleFunnel(companyID string) (analyticsSerializer.PredictiveLifecycleFunnel, error) {
	var lifecycleFunnel analyticsSerializer.PredictiveLifecycleFunnel

	err := d.db.Raw(`
        SELECT
            COUNT(*) AS total_users,

            COUNT(*) FILTER (
                WHERE COALESCE(NULLIF(data->'CustomFields'->>'AppInstall', ''), 'false')::boolean = true
            ) AS app_install,

            COUNT(*) FILTER (
                WHERE COALESCE(NULLIF(data->'CustomFields'->>'EmailVerified', ''), 'false')::boolean = true
            ) AS sign_up,

            COUNT(*) FILTER (
                WHERE COALESCE(NULLIF(data->'CustomFields'->>'KYCActivation', ''), 'false')::boolean = true
            ) AS kyc_activation,

            COUNT(*) FILTER (
                WHERE data->'CustomFields' @> '{"FirstTransaction": null}'::jsonb
                  AND data->'CustomFields'->>'FirstTransaction' <> ''
                  AND data->'CustomFields'->>'FirstTransaction' <> '0'
                  AND data->'CustomFields'->>'FirstTransaction' <> '0000-00-00'
            ) AS first_transaction,

            COUNT(*) FILTER (
                WHERE COALESCE(NULLIF(data->'CustomFields'->>'PowerUser', ''), 'false')::boolean = true
            ) AS power_user

        FROM campaigns.mt_doc_customer
        WHERE data->>'CompanyId' = '` + companyID + `'
    `).Scan(&lifecycleFunnel).Error

	if err != nil {
		return lifecycleFunnel, err
	}

	if lifecycleFunnel.TotalUsers > 0 {
		total := float64(lifecycleFunnel.TotalUsers)

		lifecycleFunnel.AppInstallAvg = float64(lifecycleFunnel.AppInstall) / total
		lifecycleFunnel.SignUpAvg = float64(lifecycleFunnel.SignUp) / total
		lifecycleFunnel.KYCActivationAvg = float64(lifecycleFunnel.KYCActivation) / total
		lifecycleFunnel.FirstTransactionAvg = float64(lifecycleFunnel.FirstTransaction) / total
		lifecycleFunnel.PowerUserAvg = float64(lifecycleFunnel.PowerUser) / total
	}

	return lifecycleFunnel, nil
}

func (d *GormRepository) FetchCampaignPerformance(companyID string) ([]analyticsSerializer.CampaignPerformance, error) {
	var campaignPerformance []analyticsSerializer.CampaignPerformance

	err := d.db.Raw(`
        SELECT
            data->>'Name' AS campaign_name,
            COALESCE(
                NULLIF(data->'CustomFields'->>'TotalRevenue', '')::bigint,
                0
            ) AS campaign_revenue
        FROM campaigns.mt_doc_campaign
        WHERE data->>'CompanyId' = ?
    `, companyID).Scan(&campaignPerformance).Error

	if err != nil {
		return nil, err
	}

	return campaignPerformance, nil
}

func (d *GormRepository) FetchChurnRate(companyID string) (analyticsSerializer.ChurnRate, error) {
	var result analyticsSerializer.ChurnRate

	err := d.db.Raw(`
		SELECT
			COUNT(*) AS total_users,
			COUNT(*) FILTER (
				WHERE data->'CustomFields'->>'LastLoginDate' IS NOT NULL
				  AND data->'CustomFields'->>'LastLoginDate' <> ''
				  AND (data->'CustomFields'->>'LastLoginDate')::timestamptz
					  >= NOW() - INTERVAL '7 days'
			) AS active_users
		FROM campaigns.mt_doc_customer
		WHERE data->>'CompanyId' = ?
	`, companyID).Scan(&result).Error

	if err != nil {
		return result, err
	}

	return result, nil
}

func (d *GormRepository) FetchSegmentAnalytics(companyID string) ([]analyticsSerializer.SegmentAnalytics, error) {

	var result []analyticsSerializer.SegmentAnalytics

	err := d.db.Debug().Raw(`
		SELECT
			data->>'Name' AS name,
			COALESCE(jsonb_array_length(data->'CustomerIds'), 0) AS size,
			0 AS growth
		FROM campaigns.mt_doc_segment
		WHERE data->>'CompanyId' = ?
	`, companyID).Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (d *GormRepository) getPaginatedAndFilteredData(
	tableName string,
	model interface{},
	limit, page int,
	sortBy string,
	filters, excludes map[string]interface{},
	joins, preloads, fields []string,
) (*paginatedResponse, error) {
	var total int64
	var results paginatedResponse

	// COUNT query without JOINs
	countQuery := d.db.Table(tableName)
	query := d.db.Table(tableName)

	if len(fields) > 0 {
		query = query.Select(strings.Join(fields, ", "))
	}

	// Apply joins
	for _, join := range joins {
		if join != "" {
			query = query.Joins(join)
		}
	}

	// Apply preloads
	for _, preload := range preloads {
		if preload != "" {
			query = query.Preload(preload)
		}
	}

	// Apply filters
	for key, value := range filters {

		switch key {
		case FilterKeyPage, FilterKeyLimit, FilterKeySortBy, FilterKeyPageSize, FilterKeyStart, FilterKeyEnd:
			continue
		}

		normalizedKey := strings.ReplaceAll(key, "__", ".")

		if value == nil {
			query = query.Where(fmt.Sprintf("%s IS NULL", normalizedKey))
			countQuery = countQuery.Where(fmt.Sprintf("%s IS NULL", normalizedKey))
			continue
		}

		if reflect.TypeOf(value).Kind() == reflect.Slice {
			countQuery = countQuery.Where(fmt.Sprintf("%s IN ?", normalizedKey), value)
			query = query.Where(fmt.Sprintf("%s IN ?", normalizedKey), value)
			continue
		}

		parts := strings.Split(normalizedKey, ".")
		if len(parts) > 1 && dto.IsStringField(parts[1]) {
			query = query.Where(fmt.Sprintf("LOWER(%s) LIKE ?", normalizedKey), fmt.Sprintf("%%%s%%", strings.ToLower(value.(string))))
			countQuery = countQuery.Where(fmt.Sprintf("LOWER(%s) LIKE ?", normalizedKey), fmt.Sprintf("%%%s%%", strings.ToLower(value.(string))))
		} else if len(parts) == 1 && dto.IsStringField(parts[0]) {
			query = query.Where(fmt.Sprintf("LOWER(%s) LIKE ?", parts[0]), fmt.Sprintf("%%%s%%", strings.ToLower(value.(string))))
			countQuery = countQuery.Where(fmt.Sprintf("LOWER(%s) LIKE ?", parts[0]), fmt.Sprintf("%%%s%%", strings.ToLower(value.(string))))
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", normalizedKey), value)
			countQuery = countQuery.Where(fmt.Sprintf("%s = ?", normalizedKey), value)
		}
	}

	// excludes
	for key, value := range excludes {
		normalizedKey := strings.ReplaceAll(key, "__", ".")

		if value == nil {
			query = query.Where(fmt.Sprintf("%s IS NOT NULL", normalizedKey))
			countQuery = countQuery.Where(fmt.Sprintf("%s IS NOT NULL", normalizedKey))
			continue
		}

		if reflect.TypeOf(value).Kind() == reflect.Slice {
			query = query.Where(fmt.Sprintf("%s NOT IN ?", normalizedKey), value)
			countQuery = countQuery.Where(fmt.Sprintf("%s NOT IN ?", normalizedKey), value)
			continue
		}

		query = query.Where(fmt.Sprintf("%s != ?", normalizedKey), value)
		countQuery = countQuery.Where(fmt.Sprintf("%s != ?", normalizedKey), value)
	}

	// Date filtering logic
	startDate, hasStart := filters["start"]
	endDate, hasEnd := filters["end"]

	if hasStart && hasEnd {
		startTime, err := parseDateValue(startDate)
		if err != nil {
			return nil, fmt.Errorf("invalid date format for start: %w: %w", err, appErrors.ErrDBInternalError)
		}
		endTime, err := parseDateValue(endDate)
		if err != nil {
			return nil, fmt.Errorf("invalid date format for end: %w: %w", err, appErrors.ErrDBInternalError)
		}
		query = query.Where(fmt.Sprintf("%s.created_at BETWEEN ? AND ?", tableName), startTime, endTime)
		countQuery = countQuery.Where(fmt.Sprintf("%s.created_at BETWEEN ? AND ?", tableName), startTime, endTime)
	} else if hasStart {
		startTime, err := parseDateValue(startDate)
		if err != nil {
			return nil, fmt.Errorf("invalid date format for start: %w: %w", err, appErrors.ErrDBInternalError)
		}
		query = query.Where(fmt.Sprintf("%s.created_at >= ?", tableName), startTime)
		countQuery = countQuery.Where(fmt.Sprintf("%s.created_at >= ?", tableName), startTime)
	} else if hasEnd {
		endTime, err := parseDateValue(endDate)
		if err != nil {
			return nil, fmt.Errorf("invalid date format for end: %w: %w", err, appErrors.ErrDBInternalError)
		}
		query = query.Where(fmt.Sprintf("%s.created_at <= ?", tableName), endTime)
		countQuery = countQuery.Where(fmt.Sprintf("%s.created_at <= ?", tableName), endTime)
	}

	// Execute the COUNT query separately (without JOINs)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("unable to count records on %s: %w", tableName, err)
	}

	// Ensure the model is a slice or pointer to slice
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	if modelType.Kind() != reflect.Slice {
		return nil, fmt.Errorf("model must be a slice or pointer to slice, got %T", model)
	}

	// Apply pagination and fetch results
	if err := query.Scopes(paginate(limit, page, sortBy, tableName)).Find(model).Error; err != nil {
		return nil, fmt.Errorf("unable to fetch paginated data from %s: %w", tableName, err)
	}

	// Calculate total pages
	var totalPages int
	if limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	} else {
		totalPages = 1
	}

	// Determine next and previous pages
	var nextPage, previousPage *int
	if page < totalPages {
		next := page + 1
		nextPage = &next
	}
	if page > 1 {
		prev := page - 1
		previousPage = &prev
	}

	// Populate results
	// results.Data = model
	results.Data = reflect.ValueOf(model).Elem().Interface()
	results.Total = total
	results.NextPage = nextPage
	results.PreviousPage = previousPage
	results.Page = page
	results.Size = limit
	results.TotalPages = totalPages

	return &results, nil
}
