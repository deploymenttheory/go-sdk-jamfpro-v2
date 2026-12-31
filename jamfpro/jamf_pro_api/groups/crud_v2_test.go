package groups

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/config"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnit_Groups_ListV2(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	svc := NewGroups(mock)

	result, resp, err := svc.ListV2(context.Background(), nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode())
	assert.NotEmpty(t, result.Results)
}

func TestUnit_Groups_GetByIDV2(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	svc := NewGroups(mock)

	result, _, err := svc.GetByIDV2(context.Background(), "1630e1d5-e0e9-449d-ad11-a5324dd16c46")
	require.NoError(t, err)
	assert.NotEmpty(t, result.GroupPlatformId)
}

func TestUnit_Groups_GetByIDV2_EmptyID(t *testing.T) {
	svc := NewGroups(mocks.NewGroupsMock())
	_, _, err := svc.GetByIDV2(context.Background(), "")
	require.Error(t, err)
}

func TestUnit_Groups_UpdateByIDV2(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	svc := NewGroups(mock)

	result, _, err := svc.UpdateByIDV2(context.Background(), "1630e1d5", &RequestUpdateGroupV2{
		GroupName: "renamed",
		Criteria:  []SubsetCriterion{{Name: "Operating System", AndOr: "and", SearchType: "like", Value: "macOS"}},
	})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUnit_Groups_UpdateByIDV2_InvalidAndOr(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	svc := NewGroups(mock)

	_, _, err := svc.UpdateByIDV2(context.Background(), "1630e1d5", &RequestUpdateGroupV2{
		Criteria: []SubsetCriterion{{Name: "Operating System", AndOr: "nope", SearchType: "like", Value: "macOS"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "andOr")
}

func TestUnit_Groups_DeleteByIDV2(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	svc := NewGroups(mock)

	resp, err := svc.DeleteByIDV2(context.Background(), "1630e1d5")
	require.NoError(t, err)
	assert.Equal(t, 204, resp.StatusCode())
}

func TestUnit_RequestUpdateGroupV2_Description(t *testing.T) {
	unset, err := json.Marshal(RequestUpdateGroupV2{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(unset))

	empty, err := json.Marshal(RequestUpdateGroupV2{GroupDescription: new("")})
	require.NoError(t, err)
	assert.JSONEq(t, `{"groupDescription":""}`, string(empty))
}

func TestUnit_Groups_UpdateByIDV2_MergePatchRequest(t *testing.T) {
	var contentType, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			raw, _ := io.ReadAll(r.Body)
			contentType, body = r.Header.Get("Content-Type"), string(raw)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"test-token","expires_in":3600}`))
	}))
	defer srv.Close()
	transport, err := client.NewTransport(&config.AuthConfig{
		InstanceDomain: srv.URL, AuthMethod: constants.AuthMethodOAuth2, ClientID: "c", ClientSecret: "s",
	})
	require.NoError(t, err)

	_, _, err = NewGroups(transport).UpdateByIDV2(context.Background(), "1", &RequestUpdateGroupV2{GroupDescription: new("")})
	require.NoError(t, err)
	assert.Equal(t, "application/merge-patch+json", contentType)
	assert.JSONEq(t, `{"groupDescription":""}`, body)
}
