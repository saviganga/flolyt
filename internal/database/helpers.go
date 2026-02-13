package database

import (
	"fmt"
	"time"
)

const (
	FilterKeyRequestID = "request_id"
	FilterKeyPage      = "page"
	FilterKeyLimit     = "limit"
	FilterKeySortBy    = "sortBy"
	FilterKeyPageSize  = "pageSize"
	FilterKeyStart     = "start"
	FilterKeyEnd       = "end"
)

func parseDateValue(value interface{}) (time.Time, error) {
	switch v := value.(type) {
	case string:
		return time.Parse("2006-01-02", v)
	case time.Time:
		return v, nil
	default:
		return time.Time{}, fmt.Errorf("unsupported type: expected string or time.Time")
	}
}
