package constants

var SourceFields = []map[string]any{
	{
		"source":          AirByteSourceTypeSalesForce,
		"fields":          []string{"souceType", "name", "client_id", "client_secret", "refresh_token"},
		"required_fields": []string{"sourceType", "start_date"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "Client",
				"fields":    []string{"client_id", "client_secret", "refresh_token"},
			},
		},
	},

	{
		"source":          AirByteHubSpotOAuth,
		"fields":          []string{"souceType", "start_date"},
		"required_fields": []string{"sourceType"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteHubSpotOAuth,
				"fields":    []string{"client_id", "client_secret", "refresh_token", "credentials_title"},
			},

			{
				"auth_type": AirByteHubSpotPrivateAppAuth,
				"fields":    []string{"credentials_title", "access_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypePipeDrive,
		"fields":          []string{"replication_start_date", "sourceType"},
		"required_fields": []string{"sourceType", "replication_start_date"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "Token",
				"fields":    []string{"api_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeZoroCRM,
		"fields":          []string{"souceType", "dc_region", "environment", "edition", "start_datetime"},
		"required_fields": []string{"sourceType", "dc_region", "environment", "edition"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "Client",
				"fields":    []string{"client_id", "client_secret", "refresh_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeMailGun,
		"fields":          []string{"souceType", "domain_region", "start_date"},
		"required_fields": []string{"sourceType", "domain_region"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "Private Key",
				"fields":    []string{"private_key"},
			},
		},
	},

	{
		"source":          AirByteSourceTypePostmarkApp,
		"fields":          []string{"souceType", "X-Postmark-Server-Token"},
		"required_fields": []string{"sourceType"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "",
				"fields":    []string{"X-Postmark-Account-Token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeMailChimp,
		"fields":          []string{"sourceType", "auth_type"},
		"required_fields": []string{"sourceType", "auth_type"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteOAuth,
				"fields":    []string{"client_id", "client_secret", "access_token"},
			},

			{
				"auth_type": AirByteMailchimpAPIKey,
				"fields":    []string{"apikey"},
			},
		},
	},
}
