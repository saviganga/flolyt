package middlewares

import (
	"errors"
	"net/http"

	"github.com/saviganga/flolyt/api/utils"
	"github.com/saviganga/flolyt/common/constants"
)

// RequestDefaultMaxSize is a middleware to limit size of request that contains no image.
// This middleware is suitable if image is transferred as base64 in request bodies rather than using multipart-form requests
func RequestDefaultMaxSize(next http.Handler) http.Handler {
	return limitRequestSize(next, constants.MaxRequestSizeForNoImage)
}

// IncreaseRequestMaxSize increases the allowed request size for a request that might contain media files such as images.
// This middleware is suitable if image is transferred as base64 in request bodies rather than using multipart-form requests
func IncreaseRequestMaxSize(next http.Handler) http.Handler {
	return limitRequestSize(next, constants.MaxRequestSizeOnImage)
}

func limitRequestSize(next http.Handler, maxSize int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		if r.ContentLength == 0 || r.ContentLength == -1 {
			r.Body = http.MaxBytesReader(w, r.Body, maxSize)
			next.ServeHTTP(w, r)
		}

		if r.ContentLength > maxSize {
			utils.SendAPIErrorResponse(w, r, http.StatusRequestEntityTooLarge, errors.New(http.StatusText(http.StatusRequestEntityTooLarge)))
			return
		}

		next.ServeHTTP(w, r)
	}
}
