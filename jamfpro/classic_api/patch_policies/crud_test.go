package patch_policies

import (
	"context"
	"encoding/xml"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/patch_policies/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupMockService creates a Service wired to a fresh PatchPoliciesMock.
func setupMockService(t *testing.T) (*PatchPolicies, *mocks.PatchPoliciesMock) {
	t.Helper()
	mock := mocks.NewPatchPoliciesMock()
	return NewPatchPolicies(mock), mock
}

// =============================================================================
// CreateBySoftwareTitleConfigID
// =============================================================================

func TestUnit_PatchPolicies_CreateBySoftwareTitleConfigID_Success(t *testing.T) {
	svc, mock := setupMockService(t)
	mock.RegisterCreateMock()

	req := &RequestPatchPolicy{
		General: General{
			Name:               "Test Policy",
			TargetVersion:      "1.0",
			DistributionMethod: "selfservice",
		},
		SoftwareTitleConfigurationID: 1,
	}
	result, resp, err := svc.CreateBySoftwareTitleConfigID(context.Background(), 1, req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, resp)

	assert.Equal(t, 201, resp.StatusCode())
	assert.Equal(t, 1, result.ID)
}

func TestUnit_PatchPolicies_CreateBySoftwareTitleConfigID_ZeroID(t *testing.T) {
	svc, _ := setupMockService(t)

	result, resp, err := svc.CreateBySoftwareTitleConfigID(context.Background(), 0, &RequestPatchPolicy{})
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "software title configuration ID must be a positive integer")
}

func TestUnit_PatchPolicies_CreateBySoftwareTitleConfigID_NilRequest(t *testing.T) {
	svc, _ := setupMockService(t)

	result, resp, err := svc.CreateBySoftwareTitleConfigID(context.Background(), 1, nil)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "request is required")
}

func TestUnit_PatchPolicies_CreateBySoftwareTitleConfigID_Conflict(t *testing.T) {
	svc, mock := setupMockService(t)
	mock.RegisterConflictErrorMock()

	result, resp, err := svc.CreateBySoftwareTitleConfigID(context.Background(), 1, &RequestPatchPolicy{})
	assert.Error(t, err)
	assert.Nil(t, result)
	require.NotNil(t, resp)
	assert.Equal(t, 409, resp.StatusCode())
}

// =============================================================================
// UpdateByID
// =============================================================================

func TestUnit_PatchPolicies_UpdateByID_Success(t *testing.T) {
	svc, mock := setupMockService(t)
	mock.RegisterUpdateByIDMock()

	req := &RequestPatchPolicy{
		General: General{
			Name:               "Updated Policy",
			TargetVersion:      "1.0",
			DistributionMethod: "selfservice",
		},
	}
	result, resp, err := svc.UpdateByID(context.Background(), 1, req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, resp)

	assert.Equal(t, 201, resp.StatusCode())
	assert.Equal(t, 1, result.ID)
}

func TestUnit_PatchPolicies_UpdateByID_ZeroID(t *testing.T) {
	svc, _ := setupMockService(t)

	result, resp, err := svc.UpdateByID(context.Background(), 0, &RequestPatchPolicy{})
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "patch policy ID must be a positive integer")
}

func TestUnit_PatchPolicies_UpdateByID_NilRequest(t *testing.T) {
	svc, _ := setupMockService(t)

	result, resp, err := svc.UpdateByID(context.Background(), 1, nil)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "request is required")
}

func TestUnit_PatchPolicies_UpdateByID_NotFound(t *testing.T) {
	svc, mock := setupMockService(t)
	mock.RegisterNotFoundErrorMock()

	result, resp, err := svc.UpdateByID(context.Background(), 999, &RequestPatchPolicy{})
	assert.Error(t, err)
	assert.Nil(t, result)
	require.NotNil(t, resp)
	assert.Equal(t, 404, resp.StatusCode())
}

// =============================================================================
// DeleteByID
// =============================================================================

func TestUnit_PatchPolicies_DeleteByID_Success(t *testing.T) {
	svc, mock := setupMockService(t)
	mock.RegisterDeleteByIDMock()

	resp, err := svc.DeleteByID(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode())
}

func TestUnit_PatchPolicies_DeleteByID_ZeroID(t *testing.T) {
	svc, _ := setupMockService(t)

	resp, err := svc.DeleteByID(context.Background(), 0)
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "patch policy ID must be a positive integer")
}

// =============================================================================
// Models
// =============================================================================

func TestUnit_PatchPolicies_RequestPatchPolicy_MarshalXML(t *testing.T) {
	req := &RequestPatchPolicy{
		General: General{
			Name:               "Test Policy",
			TargetVersion:      "1.0",
			DistributionMethod: "selfservice",
		},
		SoftwareTitleConfigurationID: 1,
	}

	out, err := xml.Marshal(req)
	require.NoError(t, err)

	body := string(out)
	assert.Contains(t, body, "<patch_policy>")
	assert.Contains(t, body, "<target_version>1.0</target_version>")
	assert.Contains(t, body, "<software_title_configuration_id>1</software_title_configuration_id>")
	assert.NotContains(t, body, "<notifications>")
}
