package analytics_serializer

type ActiveUsersCount struct {
	ActiveUsers int64 `json:"active_users"`
}

type InactiveUsersCount struct {
	InactiveUsers int64 `json:"inactive_users"`
}

type StalledActivationCount struct {
	StalledActivations int64 `json:"stalled_activations"`
}

type PredictiveLifecycleFunnel struct {
	TotalUsers int64 `json:"total_users"`

	AppInstall    int64   `json:"app_install"`
	AppInstallAvg float64 `json:"app_install_avg"`

	SignUp    int64   `json:"sign_up"`
	SignUpAvg float64 `json:"sign_up_avg"`

	KYCActivation    int64   `json:"kyc_activation"`
	KYCActivationAvg float64 `json:"kyc_activation_avg"`

	FirstTransaction    int64   `json:"first_transaction"`
	FirstTransactionAvg float64 `json:"first_transaction_avg"`

	PowerUser    int64   `json:"power_user"`
	PowerUserAvg float64 `json:"power_user_avg"`

	// RenewalLoyal int64 `json:"renewal_loyal"`

}

type CampaignPerformance struct {
	CampaignName    string `json:"campaign_name"`
	CampaignRevenue int64  `json:"campaign_revenue"`
}

type ChurnRate struct {
	ChurnRate  float64 `json:"churn_rate"`
	TotalUsers int64   `json:"total_users"`
}

type SegmentAnalytics struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Growth int64  `json:"growth"`
}
