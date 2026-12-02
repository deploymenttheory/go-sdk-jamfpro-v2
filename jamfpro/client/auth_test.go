package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/config"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"resty.dev/v3"
)

func TestAuthConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.AuthConfig
		wantErr string
	}{
		{"nil", nil, ""},
		{"missing instance", &config.AuthConfig{InstanceDomain: "", AuthMethod: constants.AuthMethodOAuth2}, "instance domain"},
		{"invalid method", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: "invalid"}, "auth method must"},
		{"oauth2 missing client_id", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodOAuth2, ClientSecret: "s"}, "client_id and client_secret"},
		{"oauth2 missing client_secret", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodOAuth2, ClientID: "c"}, "client_id and client_secret"},
		{"oauth2 ok", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}, ""},
		{"basic missing username", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodBasic, Password: "p"}, "username and password"},
		{"basic missing password", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodBasic, Username: "u"}, "username and password"},
		{"basic ok", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodBasic, Username: "u", Password: "p"}, ""},
		{"platform missing client_secret", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodPlatform, ClientID: "c"}, "client_id and client_secret"},
		{"platform both scopes", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodPlatform, ClientID: "c", ClientSecret: "s", TenantID: "t", EnvironmentID: "e"}, "mutually exclusive"},
		{"platform ok", &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: constants.AuthMethodPlatform, ClientID: "c", ClientSecret: "s", TenantID: "t"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			if tt.cfg != nil {
				err = tt.cfg.Validate()
			}
			if tt.wantErr == "" {
				if tt.cfg != nil {
					assert.NoError(t, err)
				}
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestSetupAuthentication_OAuth2(t *testing.T) {
	oauthBody := func() []byte {
		b, _ := json.Marshal(map[string]any{
			"access_token": "tok-oauth",
			"expires_in":   3600,
		})
		return b
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/oauth/token" && r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(oauthBody())
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	cfg := &config.AuthConfig{
		InstanceDomain:   srv.URL,
		AuthMethod:       constants.AuthMethodOAuth2,
		ClientID:         "cid",
		ClientSecret:     "secret",
		HideSensitiveData: true,
	}
	logger := zap.NewNop()
	restyClient := resty.New()
	restyClient.SetBaseURL(srv.URL)

	holder, err := SetupAuthentication(restyClient, cfg, logger, nil)
	require.NoError(t, err)
	require.NotNil(t, holder)
}

func TestSetupAuthentication_Basic(t *testing.T) {
	expires := time.Now().Add(24 * time.Hour)
	basicBody := func() []byte {
		b, _ := json.Marshal(map[string]any{
			"token":   "tok-basic",
			"expires": expires.Format(time.RFC3339),
		})
		return b
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/token" && r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(basicBody())
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	cfg := &config.AuthConfig{
		InstanceDomain: srv.URL,
		AuthMethod:     constants.AuthMethodBasic,
		Username:       "u",
		Password:       "p",
	}
	logger := zap.NewNop()
	restyClient := resty.New()
	restyClient.SetBaseURL(srv.URL)

	holder, err := SetupAuthentication(restyClient, cfg, logger, nil)
	require.NoError(t, err)
	require.NotNil(t, holder)
}

func TestSetupAuthentication_Platform(t *testing.T) {
	var got []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/token" && r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"tok-platform","expires_in":3600}`))
			return
		}
		got = append(got, r)
	}))
	defer srv.Close()

	cfg := &config.AuthConfig{
		InstanceDomain: srv.URL,
		AuthMethod:     constants.AuthMethodPlatform,
		ClientID:       "cid",
		ClientSecret:   "secret",
		EnvironmentID:  "env-1",
	}
	restyClient := resty.New()
	restyClient.SetBaseURL(srv.URL)

	holder, err := SetupAuthentication(restyClient, cfg, zap.NewNop(), nil)
	require.NoError(t, err)

	_, err = restyClient.R().Get("/api/v1/jamf-pro-version")
	require.NoError(t, err)
	_, err = restyClient.R().Get("/JSSResource/policies/id/1")
	require.NoError(t, err)

	require.Len(t, got, 2)
	assert.Equal(t, "/pro/v1/jamf-pro-version", got[0].URL.Path)
	assert.Equal(t, "/proclassic/policies/id/1", got[1].URL.Path)
	for _, r := range got {
		assert.Equal(t, "Bearer tok-platform", r.Header.Get("Authorization"))
		assert.Equal(t, "env-1", r.Header.Get("X-Environment-Id"))
		assert.Empty(t, r.Header.Get("X-Tenant-Id"))
	}

	assert.ErrorContains(t, holder.invalidate(), "not supported with platform auth")
	assert.ErrorContains(t, holder.keepAlive(), "not supported with platform auth")
}

func TestSetupAuthentication_InvalidMethod(t *testing.T) {
	cfg := &config.AuthConfig{InstanceDomain: "https://x.com", AuthMethod: "other", ClientID: "c", ClientSecret: "s"}
	logger := zap.NewNop()
	restyClient := resty.New()
	_, err := SetupAuthentication(restyClient, cfg, logger, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "auth method")
}
