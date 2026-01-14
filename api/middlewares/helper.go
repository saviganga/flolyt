package middlewares

import (
	"net/http"
)

func isMissingAuthorizationHeader(r *http.Request) bool {
	authHeaderValue := r.Header.Get("Authorization")
	return len(authHeaderValue) < len("Bearer ")
}
