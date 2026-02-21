package constants

var SourceFields = []map[string]any{
	{
		"source":          AirByteSourceTypeSalesForce,
		"fields":          []string{"sourceType", "name", "client_id", "client_secret", "refresh_token"},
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
		"fields":          []string{"sourceType", "start_date"},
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
		"fields":          []string{"sourceType", "dc_region", "environment", "edition", "start_datetime"},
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
		"fields":          []string{"sourceType", "domain_region", "start_date"},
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
		"fields":          []string{"sourceType", "X-Postmark-Server-Token"},
		"required_fields": []string{"sourceType", "X-Postmark-Server-Token"},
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

	{
		"source":          AirByteSourceTypeMixpanel,
		"fields":          []string{"sourceType"},
		"required_fields": []string{"sourceType"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteMixpanelProjectSecret,
				"fields":    []string{"option_title", "api_secret"},
			},

			{
				"auth_type": AirByteMixpanelServiceAccount,
				"fields":    []string{"username", "secret", "project_id", "option_title"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeSendgrid,
		"fields":          []string{"sourceType", "start_date"},
		"required_fields": []string{"sourceType", "start_date"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "API Key",
				"fields":    []string{"api_key"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeInstagram,
		"fields":          []string{"sourceType", "start_date"},
		"required_fields": []string{"sourceType", "start_date"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "",
				"fields":    []string{"access_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeTwitter,
		"fields":          []string{"sourceType", "query", "start_date", "end_date"},
		"required_fields": []string{"sourceType", "query"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "",
				"fields":    []string{"api_key"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeLinkedin,
		"fields":          []string{"org_id", "start_date", "time_granularity_type", "sourceType"},
		"required_fields": []string{"sourceType", "org_id"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteOAuth,
				"fields":    []string{"auth_method", "client_id", "client_secret", "refresh_tokem"},
			},

			{
				"auth_type": AirByteAccessToken,
				"fields":    []string{"auth_method", "access_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeShopify,
		"fields":          []string{"sourceType", "start_date", "shop", "bulk_window_in_days", "fetch_transaction_user_id", "job_product_variants_include_pres_prices", "job_termination_threshold", "job_checkpoint_interval"},
		"required_fields": []string{"sourceType", "start_date"},
		"auth_methods": []map[string]any{
			{
				"auth_type": "oAuth2.0",
				"fields":    []string{"auth_method", "client_id", "client_secret", "access_token"},
			},

			{
				"auth_type": AirByteAccessToken,
				"fields":    []string{"auth_method", "access_token"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeGoogleSheets,
		"fields":          []string{"sourceType", "spreadsheet_id", "batch_size", "names_conversion", "start_date"},
		"required_fields": []string{"sourceType", "spreadsheet_id"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteClient,
				"fields":    []string{"auth_method", "client_id", "client_secret", "refresh_token"},
			},

			{
				"auth_type": AirByteService,
				"fields":    []string{"auth_method", "service_account_info"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeGoogleAnalytics,
		"fields":          []string{"sourceType", "property_ids", "date_ranges_start_date", "window_in_days", "lookback_window", "keep_empty_rows", "convert_conversions_event"},
		"required_fields": []string{"sourceType", "query"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteClient,
				"fields":    []string{"auth_method", "client_id", "client_secret", "refresh_token"},
			},

			{
				"auth_type": AirByteService,
				"fields":    []string{"auth_method", "credentials_json"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeSnowflake,
		"fields":          []string{"sourceType", "host", "role", "warehouse", "database", "schema", "jdbc_url_params"},
		"required_fields": []string{"sourceType", "host", "role", "warehouse", "database"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteNewAirByteOauth,
				"fields":    []string{"auth_method", "client_id", "client_secret", "refresh_token", "access_token"},
			},

			{
				"auth_type": AirByteNewAirByteKeyPairAuth,
				"fields":    []string{"auth_method", "username", "private_key", "private_key_password"},
			},

			{
				"auth_type": AirByteNewAirByteUsernamePassword,
				"fields":    []string{"auth_method", "username", "private_key", "private_key_password"},
			},
		},
	},

	{
		"source":          AirByteSourceTypeBigQuery,
		"fields":          []string{"project_id", "credentials_json", "sourceType"},
		"required_fields": []string{"project_id", "credentials_json", "sourceType"},
		"auth_methods":    []map[string]any{},
	},

	{
		"source":          AirByteSourcePostgres,
		"fields":          []string{"sourceType", "host", "port", "database", "username", "schemas", "password", "jdbc_url_params", "ssl_mode", "replication_method", "tunnel_method"},
		"required_fields": []string{"sourceType", "host", "port", "database", "username"},
		"auth_methods":    []map[string]any{},
	},

	{
		"source":          AirByteSourceMySQL,
		"fields":          []string{"sourceType", "host", "port", "database", "username", "schemas", "password", "jdbc_url_params", "ssl_mode", "ssl", "tunnel_method"},
		"required_fields": []string{"sourceType", "host", "port", "database", "username", "replication_method"},
		"auth_methods": []map[string]any{},
	},

	{
		"source":          AirByteSourceMogoDB,
		"fields":          []string{"sourceType", "database_config", "initial_waiting_seconds", "queue_size", "discover_sample_size", "invalid_cdc_cursor_position_behavior", "update_capture_mode", "initial_load_timeout_hours"},
		"required_fields": []string{"sourceType", "database_config"},
		"auth_methods": []map[string]any{
			{
				"auth_type": AirByteClient,
				"fields":    []string{"auth_method", "client_id", "client_secret", "refresh_token"},
			},

			{
				"auth_type": AirByteService,
				"fields":    []string{"auth_method", "credentials_json"},
			},
		},
	},

	{
		"source":          AirByteSourceRedshift,
		"fields":          []string{"sourceType", "host", "port", "database", "username", "schemas", "password", "jdbc_url_params"},
		"required_fields": []string{"sourceType", "host", "port", "database", "username", "password"},
		"auth_methods":    []map[string]any{},
	},
}
