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
	AirByteSourceTypeSalesForce      = "salesforce"
	AirByteSourceTypeHubSpot         = "hubspot"
	AirByteSourceTypePipeDrive       = "pipedrive"
	AirByteSourceTypeZoroCRM         = "zoho-crm"
	AirByteSourceTypeMailGun         = "mailgun"
	AirByteSourceTypePostmarkApp     = "postmarkapp"
	AirByteSourceTypeMailChimp       = "mailchimp"
	AirByteSourceTypeMixpanel        = "mixpanel"
	AirByteSourceTypeDockerhub       = "dockerhub"
	AirByteSourceTypeSendgrid        = "sendgrid"
	AirByteSourceTypeInstagram       = "instagram"
	AirByteSourceTypeTwitter         = "twitter"
	AirByteSourceTypeLinkedin        = "linkedin-pages"
	AirByteSourceTypeShopify         = "shopify"
	AirByteSourceTypeGoogleSheets    = "google-sheets"
	AirByteSourceTypeAmplitude       = "amplitude"
	AirByteSourceTypeGoogleAnalytics = "google-analytics-data-api"
	AirByteSourceTypeSnowflake       = "snowflake"
	AirByteSourceTypeBigQuery        = "bigquery"
	AirByteSourcePostgres            = "postgres"
	AirByteSourceMySQL               = "mysql"
	AirByteSourceMogoDB              = "mongodb-v2"
	AirByteSourceRedshift            = "redshift"

	AirByteHubSpotPrivateAppAuth = "Private App Credentials"
	AirByteHubSpotOAuth          = "OAuth Credentials"

	AirByteMailchimpAPIKey            = "apikey"
	AirByteOAuth                      = "oauth2.0"
	AirByteAccessToken                = "access_token"
	AirByteAPIPassword                = "api_password"
	AirByteClient                     = "Client"
	AirByteService                    = "Service"
	AirByteNewAirByteOauth            = "Oauth"
	AirByteNewAirByteKeyPairAuth      = "Key Pair Authentication"
	AirByteNewAirByteUsernamePassword = "username/password"

	AirByteMixpanelProjectSecret  = "Project Secret"
	AirByteMixpanelServiceAccount = "service_account"

	AirByteClusterTypeAtlasReplicaSet       = "ATLAS_REPLICA_SET"
	AirByteClusterTypeSelfManagedReplicaSet = "SELF_MANAGED_REPLICA_SET"
)
