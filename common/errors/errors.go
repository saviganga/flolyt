// Package errors is for error related stuff
package errors

import "errors"

var (
	ErrUnsupportedFeature   = errors.New("this workflow is not supported at the moment")
	ErrMissingRequiredField = errors.New("missing required field")
	ErrAccessTokenExpired   = errors.New("access token expired")
	ErrInvalidJSON          = errors.New("invalid JSON")
	ErrDBLockError          = errors.New("database lock or timeout error")

	// ErrInternalServer is a generic error used to indicate an unexpected internal failure.
	ErrInternalServer = errors.New("internal server error")

	// ErrEnterpriseIDRequired is returned when an expected enterpriseID parameter is missing from the request.

	ErrGenericErr                    = errors.New("unable to process your request. Please try again later")
	ErrServiceUnavailable            = errors.New("service currently unavailable")
	ErrExtServiceProviderUnavailable = errors.New("service provider network error")
	ErrUnexpectedResponseContentType = errors.New("unexpected response-contentType")
	ErrDestinationServer5xx          = errors.New("destination server error")
	ErrConnectionFailed              = errors.New("connection error")
	ErrProcessingPayload             = errors.New("error processing payload")
	ErrOperationNotAllowed           = errors.New("operation not allowed")

	ErrInvalidSession             = errors.New("invalid session")
	ErrSessionExpired             = errors.New("session expired. Login again to continue")
	ErrNotAuthorizedToAccessRoute = errors.New("you are not authorized to access this route")
	ErrIPAddressNotFound          = errors.New("ip address not whitelisted. Please whitelist your ip address and try again")
)

// DB Related Errors
var (
	ErrRecordNotFound = errors.New("record not found")
	// ErrDBInternalError is a wrapper for errors encountered as a result of database internal system
	// rather than error generated as a result of wrong user input
	ErrDBInternalError     = errors.New("database internal error")
	ErrRecordAlreadyExists = errors.New("record already exists")

	// ErrGeneric is used to report error that we don't necessarily need to tell the user specific error
	ErrGeneric = errors.New("request failed, try again later")
)

type PublicError struct {
	Message string // safe to show to frontend
	Err     error  // internal detail
	Code    int
}

func (e *PublicError) Error() string {
	return e.Message
}

func (e *PublicError) Unwrap() error {
	return e.Err
}

func NewPublicError(message string, code int, err error) error {
	return &PublicError{Message: message, Err: err, Code: code}
}
