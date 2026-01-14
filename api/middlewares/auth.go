package middlewares

import (
	"errors"
	"net/http"

	appErrors "github.com/saviganga/flolyt/common/errors"
)

type ctxKey string

const (
	ctxKeyIPAddress    ctxKey = "ipAddress"
	ctxKeyURL          ctxKey = "host-url"
	ctxKeyIsSandbox    ctxKey = "is-sandbox"
)

var (
	// ErrInvalidCredentials is returned when authentication credentials are incorrect or missing.
	ErrInvalidCredentials = errors.New("invalid authentication credentials")

)

func ExtractIPAddressFromRequestContext(r *http.Request) (string, error) {
	value, ok := r.Context().Value(ctxKeyIPAddress).(string)
	if !ok || len(value) == 0 {
		return "", appErrors.ErrIPAddressNotFound
	}

	return value, nil
}

func ExtractURLFromRequestContext(r *http.Request) (string, error) {
	value, ok := r.Context().Value(ctxKeyURL).(string)
	if !ok || len(value) == 0 {
		return "", appErrors.ErrIPAddressNotFound
	}

	return value, nil
}

func ExtractIsSandboxFromRequestContext(r *http.Request) bool {
	value, ok := r.Context().Value(ctxKeyIsSandbox).(bool)
	if !ok {
		return false
	}
	return value
}
