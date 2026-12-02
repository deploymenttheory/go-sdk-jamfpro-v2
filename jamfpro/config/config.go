package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/environment"
)

// AuthConfig holds authentication configuration for the Jamf Pro API.
//
// Three authentication flows are supported:
//   - OAuth2 client credentials (recommended): POST /api/v1/oauth/token
//   - Basic auth to bearer token exchange:     POST /api/v1/auth/token
//   - Jamf Platform gateway client credentials: POST /auth/token on the gateway
//
// See: https://developer.jamf.com/jamf-pro/docs/classic-api-authentication-changes
type AuthConfig struct {
	// InstanceDomain is the Jamf Pro instance base URL (e.g. https://example.jamfcloud.com).
	// For AuthMethod "platform" it is the regional gateway URL (e.g. https://us.api.jamfcloud.com).
	InstanceDomain string

	// AuthMethod selects the authentication flow: "oauth2", "basic" or "platform".
	AuthMethod string

	// Client credentials (required when AuthMethod == "oauth2" or "platform").
	ClientID     string
	ClientSecret string

	// Basic auth credentials (required when AuthMethod == "basic").
	Username string
	Password string

	// Platform gateway scope (AuthMethod == "platform"). Set the one the API
	// integration was created at, or neither for an organization-scoped one.
	TenantID      string
	EnvironmentID string

	// TokenRefreshBufferPeriod is how far before expiry to proactively refresh
	// the token. Defaults to 5 minutes if zero.
	TokenRefreshBufferPeriod time.Duration

	// HideSensitiveData suppresses bearer token values in log output.
	// Enable in production to prevent tokens from appearing in log files.
	HideSensitiveData bool
}

// Validate checks the auth configuration for required fields.
func (a *AuthConfig) Validate() error {
	if a.InstanceDomain == "" {
		return fmt.Errorf("instance domain is required")
	}
	switch a.AuthMethod {
	case constants.AuthMethodOAuth2:
		if a.ClientID == "" || a.ClientSecret == "" {
			return fmt.Errorf("client_id and client_secret are required for oauth2")
		}
	case constants.AuthMethodBasic:
		if a.Username == "" || a.Password == "" {
			return fmt.Errorf("username and password are required for basic auth")
		}
	case constants.AuthMethodPlatform:
		if a.ClientID == "" || a.ClientSecret == "" {
			return fmt.Errorf("client_id and client_secret are required for platform auth")
		}
		// An integration is created at one level; the gateway refuses the other level's header.
		if a.TenantID != "" && a.EnvironmentID != "" {
			return fmt.Errorf("tenant_id and environment_id are mutually exclusive")
		}
	default:
		return fmt.Errorf("auth method must be %q, %q or %q", constants.AuthMethodOAuth2, constants.AuthMethodBasic, constants.AuthMethodPlatform)
	}
	return nil
}

// authConfigFile is the JSON shape for LoadAuthConfigFromFile.
type authConfigFile struct {
	InstanceDomain            string `json:"instance_domain"`
	AuthMethod                string `json:"auth_method"`
	ClientID                  string `json:"client_id"`
	ClientSecret              string `json:"client_secret"`
	Username                  string `json:"basic_auth_username"`
	Password                  string `json:"basic_auth_password"`
	TenantID                  string `json:"tenant_id"`
	EnvironmentID             string `json:"environment_id"`
	TokenRefreshBufferSeconds int    `json:"token_refresh_buffer_period_seconds"`
	HideSensitiveData         bool   `json:"hide_sensitive_data"`
}

// LoadAuthConfigFromFile loads AuthConfig from a JSON file.
// Expected keys: instance_domain, auth_method; for oauth2: client_id, client_secret; for basic: basic_auth_username, basic_auth_password;
// for platform: client_id, client_secret and optionally tenant_id or environment_id.
// Optional: token_refresh_buffer_period_seconds (default 300).
func LoadAuthConfigFromFile(path string) (*AuthConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	var c authConfigFile
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	buffer := time.Duration(c.TokenRefreshBufferSeconds) * time.Second
	if buffer == 0 {
		buffer = 5 * time.Minute
	}
	return &AuthConfig{
		InstanceDomain:           c.InstanceDomain,
		AuthMethod:               c.AuthMethod,
		ClientID:                 c.ClientID,
		ClientSecret:             c.ClientSecret,
		Username:                 c.Username,
		Password:                 c.Password,
		TenantID:                 c.TenantID,
		EnvironmentID:            c.EnvironmentID,
		TokenRefreshBufferPeriod: buffer,
		HideSensitiveData:        c.HideSensitiveData,
	}, nil
}

// AuthConfigFromEnv builds AuthConfig from environment variables.
// Required: INSTANCE_DOMAIN, AUTH_METHOD; for oauth2: CLIENT_ID, CLIENT_SECRET; for basic: BASIC_AUTH_USERNAME, BASIC_AUTH_PASSWORD;
// for platform: CLIENT_ID, CLIENT_SECRET and optionally TENANT_ID or ENVIRONMENT_ID.
// Optional: TOKEN_REFRESH_BUFFER_SECONDS (default 300), HIDE_SENSITIVE_DATA (default false).
func AuthConfigFromEnv() *AuthConfig {
	bufferSec := environment.GetEnvAsInt("TOKEN_REFRESH_BUFFER_SECONDS", 300)
	return &AuthConfig{
		InstanceDomain:           environment.GetEnv("INSTANCE_DOMAIN", ""),
		AuthMethod:               environment.GetEnv("AUTH_METHOD", ""),
		ClientID:                 environment.GetEnv("CLIENT_ID", ""),
		ClientSecret:             environment.GetEnv("CLIENT_SECRET", ""),
		Username:                 environment.GetEnv("BASIC_AUTH_USERNAME", ""),
		Password:                 environment.GetEnv("BASIC_AUTH_PASSWORD", ""),
		TenantID:                 environment.GetEnv("TENANT_ID", ""),
		EnvironmentID:            environment.GetEnv("ENVIRONMENT_ID", ""),
		TokenRefreshBufferPeriod: time.Duration(bufferSec) * time.Second,
		HideSensitiveData:        environment.GetEnvAsBool("HIDE_SENSITIVE_DATA", false),
	}
}
