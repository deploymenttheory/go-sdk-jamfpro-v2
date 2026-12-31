package self_service_branding_upload

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/config"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/self_service_branding_upload/mocks"
	"github.com/stretchr/testify/require"
)

func setupMockService(t *testing.T) (*SelfServiceBrandingUpload, *mocks.SelfServiceBrandingUploadMock) {
	t.Helper()
	mock := mocks.NewSelfServiceBrandingUploadMock()
	mock.RegisterUploadMock()
	return NewSelfServiceBrandingUpload(mock), mock
}

func TestUnit_SelfServiceBrandingUpload_Upload_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	r := strings.NewReader("fake png bytes")
	result, resp, err := svc.Upload(context.Background(), r, 14, "branding.png")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, []int{200, 201}, resp.StatusCode())
	require.NotEmpty(t, result.URL)
	require.Contains(t, result.URL, "uploaded-branding.png")
}

func TestUnit_SelfServiceBrandingUpload_Upload_DefaultFileName(t *testing.T) {
	svc, _ := setupMockService(t)
	r := strings.NewReader("fake png bytes")
	result, resp, err := svc.Upload(context.Background(), r, 14, "")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.NotEmpty(t, result.URL)
}

func TestUnit_SelfServiceBrandingUpload_UploadFromFile_FileNotFound(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.UploadFromFile(context.Background(), "/nonexistent/path/branding.png")
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "open branding image file")
}

func TestUnit_SelfServiceBrandingUpload_UploadFromFile_Success(t *testing.T) {
	svc, _ := setupMockService(t)

	f, err := os.CreateTemp(t.TempDir(), "branding-*.png")
	require.NoError(t, err)
	_, err = f.WriteString("fake png bytes")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	result, resp, err := svc.UploadFromFile(context.Background(), f.Name())
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, []int{200, 201}, resp.StatusCode())
	require.NotEmpty(t, result.URL)
}

func TestUnit_SelfServiceBrandingUpload_Upload_Error(t *testing.T) {
	mock := mocks.NewSelfServiceBrandingUploadMock()
	svc := NewSelfServiceBrandingUpload(mock)

	r := strings.NewReader("fake png bytes")
	result, resp, err := svc.Upload(context.Background(), r, 14, "branding.png")
	require.Error(t, err)
	require.Nil(t, result)
	_ = resp
}

// The name of a downloaded file must not change the part's content type.
func TestUnit_SelfServiceBrandingUpload_Upload_AlwaysPNG(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/self-service/branding/images" {
			_, _ = w.Write([]byte(`{"access_token":"t","expires_in":3600}`))
			return
		}
		_, header, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		got = append(got, header.Header.Get("Content-Type"))
		_, _ = w.Write([]byte(`{"url":"u"}`))
	}))
	defer srv.Close()

	transport, err := client.NewTransport(&config.AuthConfig{
		InstanceDomain: srv.URL,
		AuthMethod:     constants.AuthMethodOAuth2,
		ClientID:       "id",
		ClientSecret:   "secret",
	})
	require.NoError(t, err)
	svc := NewSelfServiceBrandingUpload(transport)

	for _, name := range []string{"a.png", "a.jpg", "a.bin", "a"} {
		_, _, err := svc.Upload(context.Background(), strings.NewReader("x"), 1, name)
		require.NoError(t, err)
	}
	require.Equal(t, []string{"image/png", "image/png", "image/png", "image/png"}, got)
}
