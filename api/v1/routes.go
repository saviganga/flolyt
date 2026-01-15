// Package v1 is api version 1
package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	airByteAppHandler "github.com/saviganga/flolyt/api/v1/handlers/data_ingest"
	helloHandler "github.com/saviganga/flolyt/api/v1/handlers/hello"
	organisationHandler "github.com/saviganga/flolyt/api/v1/handlers/organisations"
	"github.com/saviganga/flolyt/internal/services"
)

// Routes adds current version routes to router
func Routes(
	router chi.Router,
	bundle *services.Bundle,
) http.Handler {
	router.Mount("/hello", addHelloRoutes())
	router.Mount("/airbyte", addAirByteRoutes(bundle))
	router.Mount("/organisations", addOrganisationRoutes(bundle))

	return router
}

func addAirByteRoutes(bundle *services.Bundle) http.Handler {
	router := chi.NewRouter()
	router.Get("/create_access_token", airByteAppHandler.CreateAirByteAccessToken(bundle.DataIngestService))
	router.Get("/get_access_token", airByteAppHandler.FetchAirByteAccessToken(bundle.DataIngestService))

	return router
}

func addHelloRoutes() http.Handler {
	router := chi.NewRouter()

	router.Get("/", helloHandler.Hello())

	return router
}

func addOrganisationRoutes(bundle *services.Bundle) http.Handler {
	router := chi.NewRouter()
	router.Post("/create_source", organisationHandler.CreateOrganisationSource(bundle.OrganisationService))
	// router.Get("/create_connection", airByteAppHandler.FetchAirByteAccessToken(bundle.DataIngestService))
	// router.Get("/sync_data", airByteAppHandler.FetchAirByteAccessToken(bundle.DataIngestService))

	return router
}
