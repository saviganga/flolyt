// Package v1 is api version 1
package v1

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	analyticsHandler "github.com/saviganga/flolyt/api/v1/handlers/analytics"
	airByteAppHandler "github.com/saviganga/flolyt/api/v1/handlers/data_ingest"
	helloHandler "github.com/saviganga/flolyt/api/v1/handlers/hello"
	organisationHandler "github.com/saviganga/flolyt/api/v1/handlers/organisations"
	"github.com/saviganga/flolyt/common/constants"
	"github.com/saviganga/flolyt/config"
	"github.com/saviganga/flolyt/internal/services"
)

// Routes adds current version routes to router
func Routes(
	router chi.Router,
	bundle *services.Bundle,
	cfg *config.Config,
) http.Handler {
	router.Mount("/hello", addHelloRoutes())
	router.Mount("/airbyte", addAirByteRoutes(bundle, cfg))
	router.Mount("/organisations", addOrganisationRoutes(bundle))
	router.Mount("/analytics", addAnalyticsRoutes(bundle))

	return router
}

func addAirByteRoutes(bundle *services.Bundle, cfg *config.Config) http.Handler {
	router := chi.NewRouter()
	router.Get("/create_access_token", airByteAppHandler.CreateAirByteAccessToken(bundle.DataIngestService))
	router.Get("/get_access_token", airByteAppHandler.FetchAirByteAccessToken(bundle.DataIngestService))
	router.Get("/get_source_fields", airByteAppHandler.FetchAirByteSourceFields())
	router.Post("/create_destination", airByteAppHandler.CreateDestination(bundle.DataIngestService, cfg))
	router.Get("/destinations", airByteAppHandler.FetchDestinations(bundle.DataIngestService))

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
	router.Post("/create_connection", organisationHandler.CreateOrganisationConnection(bundle.OrganisationService))
	router.Post("/sync_data", organisationHandler.SyncData(bundle.OrganisationService))

	router.Get(fmt.Sprintf("/{%s}/sources", constants.URLParamCompanyID), organisationHandler.FetchOrganisationSources(bundle.OrganisationService))
	router.Get(fmt.Sprintf("/{%s}/connections", constants.URLParamCompanyID), organisationHandler.FetchOrganisationConnections(bundle.OrganisationService))

	return router
}

func addAnalyticsRoutes(bundle *services.Bundle) http.Handler {
	router := chi.NewRouter()
	router.Get(fmt.Sprintf("/{%s}/active_users_count", constants.URLParamCompanyID), analyticsHandler.FetchActiveUsers(bundle.AnalyticsService))
	router.Get(fmt.Sprintf("/{%s}/stalled_activations_count", constants.URLParamCompanyID), analyticsHandler.FetchInactiveUsers(bundle.AnalyticsService))
	router.Get(fmt.Sprintf("/{%s}/predictive_lifecycle_funnel", constants.URLParamCompanyID), analyticsHandler.FetchPredictiveLifecycleFunnel(bundle.AnalyticsService))
	router.Get(fmt.Sprintf("/{%s}/campaign_performance", constants.URLParamCompanyID), analyticsHandler.FetchCampaignPerformance(bundle.AnalyticsService))
	router.Get(fmt.Sprintf("/{%s}/churn_rate", constants.URLParamCompanyID), analyticsHandler.FetchChurnRate(bundle.AnalyticsService))
	router.Get(fmt.Sprintf("/{%s}/segment_analytics", constants.URLParamCompanyID), analyticsHandler.FetchSegmentAnalytics(bundle.AnalyticsService))

	return router
}
