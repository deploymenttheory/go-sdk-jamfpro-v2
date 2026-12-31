package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/config"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// These tests verify that NewTransport correctly reads and applies each
// TransportSettings field. Options are constructed inline rather than via
// the With* helpers (which live in the root jamfpro package) so that this
// package remains cycle-free.

func TestNewTransport_BaseURL(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.BaseURL = "https://custom.example.com"
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, "https://custom.example.com", tr.BaseURL)
}

func TestNewTransport_CustomLogger(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	logger := zap.NewNop()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.Logger = logger
		return nil
	})
	require.NoError(t, err)
	assert.Same(t, logger, tr.GetLogger())
}

func TestNewTransport_OptionError(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	_, err := NewTransport(cfg, func(s *TransportSettings) error {
		return fmt.Errorf("logger cannot be nil")
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "logger")
}

func TestNewTransport_Timeout(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	_, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.Timeout = 30 * time.Second
		return nil
	})
	require.NoError(t, err)
}

func TestNewTransport_RetrySettings(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	_, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.RetryCount = 2
		s.RetryWaitTime = time.Second
		s.RetryMaxWaitTime = 10 * time.Second
		return nil
	})
	require.NoError(t, err)
}

func TestNewTransport_UserAgent_GlobalHeaders(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.UserAgent = "custom/1.0"
		s.GlobalHeaders = map[string]string{"A": "a", "B": "b"}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, "custom/1.0", tr.userAgent)
	assert.Equal(t, "a", tr.globalHeaders["A"])
	assert.Equal(t, "b", tr.globalHeaders["B"])
}

func TestNewTransport_CustomCookies(t *testing.T) {
	var got sync.Map // request path -> cookie value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("jpro-ingress"); err == nil {
			got.Store(r.URL.Path, c.Value)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"test-token","expires_in":3600}`))
	}))
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.CustomCookies = []*http.Cookie{{Name: "jpro-ingress", Value: "abc"}}
		return nil
	})
	require.NoError(t, err)

	_, err = tr.NewRequest(context.Background()).Get("/api/v1/jamf-pro-version")
	require.NoError(t, err)

	for _, path := range []string{"/api/v1/oauth/token", "/api/v1/jamf-pro-version"} {
		value, _ := got.Load(path)
		assert.Equal(t, "abc", value, path)
	}
}

func TestNewTransport_TLSAndProxyOptions(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	_, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.ProxyURL = "http://proxy:8080"
		s.TLSClientConfig = &tls.Config{}
		s.HTTPTransport = http.DefaultTransport
		s.InsecureSkipVerify = true
		return nil
	})
	require.NoError(t, err)
}

func TestNewTransport_ConcurrencyAndDelays(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.MaxConcurrentRequests = 2
		s.MandatoryRequestDelay = time.Millisecond
		s.TotalRetryDuration = 10 * time.Second
		return nil
	})
	require.NoError(t, err)
	assert.NotNil(t, tr.sem)
	assert.Greater(t, tr.requestDelay, time.Duration(0))
	assert.Greater(t, tr.totalRetryDuration, time.Duration(0))
}

func TestNewTransport_MaxConcurrentRequests_Zero(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.MaxConcurrentRequests = 0
		return nil
	})
	require.NoError(t, err)
	assert.Nil(t, tr.sem)
}

func TestNewTransport_Debug(t *testing.T) {
	srv := newMockAuthServer(t)
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	_, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.Debug = true
		return nil
	})
	require.NoError(t, err)
}

func TestNewTransport_NegativeRetryCountTurnsRetriesOff(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/oauth/token" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"t","expires_in":3600}`))
			return
		}
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	cfg := &config.AuthConfig{InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s"}
	tr, err := NewTransport(cfg, func(s *TransportSettings) error {
		s.RetryCount = -1
		return nil
	})
	require.NoError(t, err)

	_, err = tr.NewRequest(context.Background()).Get("/api/unavailable")
	require.Error(t, err)
	assert.EqualValues(t, 1, requests.Load())
}
