package app_installers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/app_installers/mocks"
	"github.com/stretchr/testify/require"
)

func setupMockService(t *testing.T) (*AppInstallers, *mocks.AppInstallersMock) {
	t.Helper()
	mock := mocks.NewAppInstallersMock()
	mock.RegisterMocks()
	return NewAppInstallers(mock), mock
}

func TestUnit_AppInstallers_ListTitlesV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.ListTitlesV1(context.Background(), nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, 1, result.TotalCount)
	require.Len(t, result.Results, 1)
	require.Equal(t, "1", result.Results[0].ID)
}

func TestUnit_AppInstallers_GetTitleByIDV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.GetTitleByIDV1(context.Background(), "1")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, "1", result.ID)
	require.Equal(t, "Example App", result.TitleName)
}

func TestUnit_AppInstallers_ListDeploymentsV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.ListDeploymentsV1(context.Background(), nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, 1, result.TotalCount)
}

func TestUnit_AppInstallers_GetDeploymentByIDV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.GetDeploymentByIDV1(context.Background(), "1")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, "1", result.ID)
}

func TestUnit_AppInstallers_CreateDeploymentV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	req := &RequestDeployment{Name: "New", AppTitleId: "1"}
	result, resp, err := svc.CreateDeploymentV1(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 201, resp.StatusCode())
	require.Equal(t, "2", result.ID)
}

func TestUnit_AppInstallers_RequestDeployment_SendsUnsetSettings(t *testing.T) {
	body, err := json.Marshal(&RequestDeployment{})
	require.NoError(t, err)
	require.Contains(t, string(body), `"notificationSettings":{"relaunch":null}`)
	require.Contains(t, string(body), `"selfServiceSettings":{"includeInFeaturedCategory":null,"includeInComplianceCategory":null,"forceViewDescription":null}`)
}

func TestUnit_AppInstallers_DeleteDeploymentByIDV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	resp, err := svc.DeleteDeploymentByIDV1(context.Background(), "1")
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, 204, resp.StatusCode())
}

func TestUnit_AppInstallers_UpdateDeploymentByIDV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	enabled := true
	req := &RequestDeployment{Name: "Updated Deployment", AppTitleId: "1", Enabled: &enabled}
	result, resp, err := svc.UpdateDeploymentByIDV1(context.Background(), "1", req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, "1", result.ID)
	require.Equal(t, "Example Deployment", result.Name)
}

func TestUnit_AppInstallers_UpdateDeploymentByIDV1_EmptyID(t *testing.T) {
	svc, _ := setupMockService(t)
	req := &RequestDeployment{Name: "Updated Deployment", AppTitleId: "1"}
	result, resp, err := svc.UpdateDeploymentByIDV1(context.Background(), "", req)
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "id is required")
}

func TestUnit_AppInstallers_UpdateDeploymentByIDV1_NilRequest(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.UpdateDeploymentByIDV1(context.Background(), "1", nil)
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "request is required")
}

func TestUnit_AppInstallers_GetTitleByIDV1_EmptyID(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.GetTitleByIDV1(context.Background(), "")
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "title ID is required")
}

func TestUnit_AppInstallers_GetDeploymentByIDV1_EmptyID(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.GetDeploymentByIDV1(context.Background(), "")
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "deployment ID is required")
}

func TestUnit_AppInstallers_CreateDeploymentV1_NilRequest(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.CreateDeploymentV1(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "request is required")
}

func TestUnit_AppInstallers_DeleteDeploymentByIDV1_EmptyID(t *testing.T) {
	svc, _ := setupMockService(t)
	resp, err := svc.DeleteDeploymentByIDV1(context.Background(), "")
	require.Error(t, err)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "deployment ID is required")
}

func TestUnit_AppInstallers_ListTitlesV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	result, resp, err := svc.ListTitlesV1(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_GetTitleByIDV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	result, resp, err := svc.GetTitleByIDV1(context.Background(), "1")
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_ListDeploymentsV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	result, resp, err := svc.ListDeploymentsV1(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_GetDeploymentByIDV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	result, resp, err := svc.GetDeploymentByIDV1(context.Background(), "1")
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_CreateDeploymentV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	req := &RequestDeployment{Name: "New", AppTitleId: "1"}
	result, resp, err := svc.CreateDeploymentV1(context.Background(), req)
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_UpdateDeploymentByIDV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	enabled := true
	req := &RequestDeployment{Name: "Updated", AppTitleId: "1", Enabled: &enabled}
	result, resp, err := svc.UpdateDeploymentByIDV1(context.Background(), "1", req)
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_DeleteDeploymentByIDV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	resp, err := svc.DeleteDeploymentByIDV1(context.Background(), "1")
	require.Error(t, err)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_GetGlobalSettingsV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.GetGlobalSettingsV1(context.Background())
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.Equal(t, 4, result.EndUserExperienceSettings.NotificationInterval)
	require.Equal(t, 48, result.EndUserExperienceSettings.Deadline)
	require.NotNil(t, result.EndUserExperienceSettings.Relaunch)
	require.False(t, *result.EndUserExperienceSettings.Relaunch)
	require.NotNil(t, result.EndUserExperienceSettings.Suppress)
	require.True(t, *result.EndUserExperienceSettings.Suppress)

	controls := result.DeploymentProcessControls
	require.NotNil(t, controls)
	require.Equal(t, 500, controls.CommandsBatchSize)
	require.NotNil(t, controls.BatchFrequencyInMinutes)
	require.Equal(t, 60, *controls.BatchFrequencyInMinutes)
	require.Equal(t, []string{"MONDAY", "TUESDAY"}, controls.DaysOfWeek)
	require.NotNil(t, controls.FromTimeOfDay)
	require.Equal(t, "22:00:00Z", *controls.FromTimeOfDay)
	require.NotNil(t, controls.ToTimeOfDay)
	require.Equal(t, "23:30:00Z", *controls.ToTimeOfDay)
}

func TestUnit_AppInstallers_GetGlobalSettingsV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	result, resp, err := svc.GetGlobalSettingsV1(context.Background())
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}

func TestUnit_AppInstallers_UpdateGlobalSettingsV1_Success(t *testing.T) {
	svc, _ := setupMockService(t)
	req := &ResourceGlobalSettings{
		EndUserExperienceSettings: DeploymentSubsetNotificationSettings{NotificationInterval: 4, Deadline: 48},
		DeploymentProcessControls: &GlobalSettingsSubsetDeploymentProcessControls{CommandsBatchSize: 500},
	}
	result, resp, err := svc.UpdateGlobalSettingsV1(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 200, resp.StatusCode())
	require.NotNil(t, result.DeploymentProcessControls)
	require.Equal(t, 500, result.DeploymentProcessControls.CommandsBatchSize)
}

func TestUnit_AppInstallers_UpdateGlobalSettingsV1_NilRequest(t *testing.T) {
	svc, _ := setupMockService(t)
	result, resp, err := svc.UpdateGlobalSettingsV1(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, result)
	require.Nil(t, resp)
	require.Contains(t, err.Error(), "request is required")
}

func TestUnit_AppInstallers_UpdateGlobalSettingsV1_Error(t *testing.T) {
	mock := mocks.NewAppInstallersMock()
	mock.RegisterErrorMocks()
	svc := NewAppInstallers(mock)
	req := &ResourceGlobalSettings{}
	result, resp, err := svc.UpdateGlobalSettingsV1(context.Background(), req)
	require.Error(t, err)
	require.Nil(t, result)
	require.NotNil(t, resp)
}
