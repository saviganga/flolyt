package constants

// general
const (
	MaxRequestSizeForNoImage = 5 << 20  // 5MB limit
	MaxRequestSizeOnImage    = 10 << 20 // 10MB
)

// error statuses
const (
	FailedStatus        = "FAILED"
	SuccessStatus       = "SUCCESS"
	InternalErrorStatus = "INTERNAL SERVER ERROR"
)

// airbyte source types
const (
	AirByteSourceTypeSalesForce  = "salesforce"
	AirByteSourceTypeHubSpot     = "hubspot"
	AirByteSourceTypePipeDrive   = "pipedrive"
	AirByteSourceTypeZoroCRM     = "zoho-crm"
	AirByteSourceTypeMailGun     = "mailgun"
	AirByteSourceTypePostmarkApp = "postmarkapp"

	AirByteHubSpotPrivateAppAuth = "Private App Credentials"
	AirByteHubSpotOAuth          = "OAuth Credentials"
)
