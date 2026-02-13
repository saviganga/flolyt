package database

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

const (
	// PageSortDirectionAscending string value asc
	PageSortDirectionAscending string = "asc"
	// PageSortDirectionDescending string value desc
	PageSortDirectionDescending string = "desc"
)

type paginatedResponse struct {
	Data           interface{} `json:"data"`
	SerializedData interface{} `json:"serialized_data"`
	Total          int64       `json:"total"`
	Page           int         `json:"page"`
	Size           int         `json:"size"`
	NextPage       *int        `json:"nextPage,omitempty"`
	PreviousPage   *int        `json:"previousPage,omitempty"`
	TotalPages     int         `json:"total_pages"`
}

type PaginationData struct {
	TotalPages  int
	TotalItems  int
	CurrentPage int
}

func paginate(limit, page int, sortBy string, tableName string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// Default sortBy to "desc" if not provided
		if sortBy == "" {
			sortBy = PageSortDirectionDescending
		} else {
			sortBy = strings.ToLower(sortBy)
		}

		if sortBy != PageSortDirectionAscending && sortBy != PageSortDirectionDescending {
			sortBy = PageSortDirectionDescending
		}
		// If limit and page are 0, fetch all records
		if limit == 0 && page == 0 {
			limit = 20
			page = 1
			// return db.Order(fmt.Sprintf("%s.created_at %s", tableName, sortBy))
		}

		// Calculate offset
		offset := (page - 1) * limit

		return db.Order(fmt.Sprintf("%s.created_at %s", tableName, sortBy)).Offset(offset).Limit(limit)
	}
}
