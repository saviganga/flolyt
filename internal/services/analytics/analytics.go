package analytics

import (
	"fmt"
	"time"

	appErrors "github.com/saviganga/flolyt/common/errors"
	"github.com/saviganga/flolyt/internal/database"
	analyticsSerializer "github.com/saviganga/flolyt/internal/database/serializers/analytics"
	"github.com/saviganga/flolyt/internal/logger"
)

type AnalyticsService struct {
	log  logger.Logger
	repo database.Repository
}

func NewAnalyticsService(log logger.Logger, repo database.Repository) *AnalyticsService {
	return &AnalyticsService{
		log:  log,
		repo: repo,
	}
}

func (a *AnalyticsService) FetchActiveUsers(companyID, monthParam string) (analyticsSerializer.ActiveUsersCount, error) {

	month, err := time.Parse("2006-01", monthParam)
	if err != nil {
		a.log.Error(fmt.Errorf("invalid month format, expected YYYY-MM: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.ActiveUsersCount{}, appErrors.ErrGeneric
	}

	activeUsersCount, err := a.repo.FetchActiveUsers(companyID, month)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch active users count: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.ActiveUsersCount{}, appErrors.ErrGenericErr
	}

	return activeUsersCount, nil

}

func (a *AnalyticsService) FetchInactiveUsers(companyID string) (analyticsSerializer.InactiveUsersCount, error) {

	inactiveUsersCount, err := a.repo.FetchCompanyStalledActivationUsers(companyID)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch stalled activation count: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.InactiveUsersCount{}, appErrors.ErrGenericErr
	}

	return inactiveUsersCount, nil

}

func (a *AnalyticsService) FetchStalledActivationCount() (analyticsSerializer.StalledActivationCount, error) {

	stalledActivationCounts, err := a.repo.FetchStalledActivationCount()
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch stalled activation count: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.StalledActivationCount{}, appErrors.ErrGenericErr
	}

	return stalledActivationCounts, nil

}

func (a *AnalyticsService) FetchPredictiveLifecycleFunnel(companyID string) (analyticsSerializer.PredictiveLifecycleFunnel, error) {

	stalledActivationCounts, err := a.repo.FetchPredictiveLifecycleFunnel(companyID)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch predictive lifecycle funnel: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.PredictiveLifecycleFunnel{}, appErrors.ErrGenericErr
	}

	return stalledActivationCounts, nil

}

func (a *AnalyticsService) FetchCampaignPerformance(companyID string) ([]analyticsSerializer.CampaignPerformance, error) {

	campaignPerformance, err := a.repo.FetchCampaignPerformance(companyID)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch campaign performance: %w", err), logger.ComponentDatabase, "")
		return []analyticsSerializer.CampaignPerformance{}, appErrors.ErrGenericErr
	}

	return campaignPerformance, nil

}

func (a *AnalyticsService) FetchChurnRate(companyID string) (analyticsSerializer.ChurnRate, error) {

	churnRate, err := a.repo.FetchChurnRate(companyID)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch churn rate: %w", err), logger.ComponentDatabase, "")
		return analyticsSerializer.ChurnRate{}, appErrors.ErrGenericErr
	}

	return churnRate, nil
}

func (a *AnalyticsService) FetchSegmentAnalytics(companyID string) ([]analyticsSerializer.SegmentAnalytics, error) {

	segmentAnalytics, err := a.repo.FetchSegmentAnalytics(companyID)
	if err != nil {
		a.log.Error(fmt.Errorf("failed to fetch segment analytics: %w", err), logger.ComponentDatabase, "")
		return []analyticsSerializer.SegmentAnalytics{}, appErrors.ErrGenericErr
	}

	return segmentAnalytics, nil
}
