package app_installers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"resty.dev/v3"
)

type (
	// Service handles communication with the app installers-related methods of the Jamf Pro API.
	//
	// Jamf Pro API docs: Undocumented
	AppInstallers struct {
		client client.Client
	}
)

func NewAppInstallers(client client.Client) *AppInstallers {
	return &AppInstallers{client: client}
}

// ListTitlesV1 returns all app installer titles, reading every page.
// URL: GET /api/v1/app-installers/titles
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) ListTitlesV1(ctx context.Context, rsqlQuery map[string]string) (*ListTitlesResponse, *resty.Response, error) {
	var result ListTitlesResponse

	endpoint := constants.EndpointJamfProAppInstallersTitlesV1

	mergePage := func(pageData []byte) error {
		var items []ResourceJamfAppCatalogAppInstaller
		if err := json.Unmarshal(pageData, &items); err != nil {
			return fmt.Errorf("failed to unmarshal page: %w", err)
		}
		result.Results = append(result.Results, items...)
		return nil
	}

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetQueryParams(rsqlQuery).
		GetPaginated(endpoint, mergePage)
	if err != nil {
		return nil, resp, fmt.Errorf("failed to list app installer titles: %w", err)
	}

	result.TotalCount = len(result.Results)

	return &result, resp, nil
}

// GetTitleByIDV1 returns the specified app installer title by ID.
// URL: GET /api/v1/app-installers/titles/{id}
// Jamf Pro API docs: Undocumented-id
func (s *AppInstallers) GetTitleByIDV1(ctx context.Context, id string) (*ResourceJamfAppCatalogAppInstaller, *resty.Response, error) {
	if id == "" {
		return nil, nil, fmt.Errorf("title ID is required")
	}
	endpoint := fmt.Sprintf("%s/%s", constants.EndpointJamfProAppInstallersTitlesV1, id)
	var result ResourceJamfAppCatalogAppInstaller

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetResult(&result).
		Get(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// ListDeploymentsV1 returns all app installer deployments, reading every page.
// URL: GET /api/v1/app-installers/deployments
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) ListDeploymentsV1(ctx context.Context, rsqlQuery map[string]string) (*ListDeploymentsResponse, *resty.Response, error) {
	var result ListDeploymentsResponse

	endpoint := constants.EndpointJamfProAppInstallersDeploymentsV1

	mergePage := func(pageData []byte) error {
		var items []ResourceJamfAppCatalogDeployment
		if err := json.Unmarshal(pageData, &items); err != nil {
			return fmt.Errorf("failed to unmarshal page: %w", err)
		}
		result.Results = append(result.Results, items...)
		return nil
	}

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetQueryParams(rsqlQuery).
		GetPaginated(endpoint, mergePage)
	if err != nil {
		return nil, resp, fmt.Errorf("failed to list app installer deployments: %w", err)
	}

	result.TotalCount = len(result.Results)

	return &result, resp, nil
}

// GetDeploymentByIDV1 returns the specified deployment by ID.
// URL: GET /api/v1/app-installers/deployments/{id}
// Jamf Pro API docs: Undocumented-id
func (s *AppInstallers) GetDeploymentByIDV1(ctx context.Context, id string) (*ResourceJamfAppCatalogDeployment, *resty.Response, error) {
	if id == "" {
		return nil, nil, fmt.Errorf("deployment ID is required")
	}
	endpoint := fmt.Sprintf("%s/%s", constants.EndpointJamfProAppInstallersDeploymentsV1, id)
	var result ResourceJamfAppCatalogDeployment

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetResult(&result).
		Get(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// CreateDeploymentV1 creates a new app installer deployment.
// URL: POST /api/v1/app-installers/deployments
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) CreateDeploymentV1(ctx context.Context, request *RequestDeployment) (*CreateDeploymentResponse, *resty.Response, error) {
	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var result CreateDeploymentResponse

	endpoint := constants.EndpointJamfProAppInstallersDeploymentsV1

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetHeader("Content-Type", constants.ApplicationJSON).
		SetBody(request).
		SetResult(&result).
		Post(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// UpdateDeploymentByIDV1 updates the specified deployment by ID.
// URL: PUT /api/v1/app-installers/deployments/{id}
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) UpdateDeploymentByIDV1(ctx context.Context, id string, request *RequestDeployment) (*ResourceJamfAppCatalogDeployment, *resty.Response, error) {
	if id == "" {
		return nil, nil, fmt.Errorf("id is required")
	}

	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	endpoint := fmt.Sprintf("%s/%s", constants.EndpointJamfProAppInstallersDeploymentsV1, id)

	var result ResourceJamfAppCatalogDeployment

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetHeader("Content-Type", constants.ApplicationJSON).
		SetBody(request).
		SetResult(&result).
		Put(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// DeleteDeploymentByIDV1 removes the specified deployment by ID.
// URL: DELETE /api/v1/app-installers/deployments/{id}
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) DeleteDeploymentByIDV1(ctx context.Context, id string) (*resty.Response, error) {
	if id == "" {
		return nil, fmt.Errorf("deployment ID is required")
	}
	endpoint := fmt.Sprintf("%s/%s", constants.EndpointJamfProAppInstallersDeploymentsV1, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		Delete(endpoint)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

// GetGlobalSettingsV1 returns the Jamf App Catalog global settings.
// URL: GET /api/v1/app-installers/global-settings
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) GetGlobalSettingsV1(ctx context.Context) (*ResourceGlobalSettings, *resty.Response, error) {
	endpoint := constants.EndpointJamfProAppInstallersV1 + "/global-settings"
	var result ResourceGlobalSettings

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetResult(&result).
		Get(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// UpdateGlobalSettingsV1 updates the Jamf App Catalog global settings.
// URL: PUT /api/v1/app-installers/global-settings
// Jamf Pro API docs: Undocumented
func (s *AppInstallers) UpdateGlobalSettingsV1(ctx context.Context, request *ResourceGlobalSettings) (*ResourceGlobalSettings, *resty.Response, error) {
	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	endpoint := constants.EndpointJamfProAppInstallersV1 + "/global-settings"

	var result ResourceGlobalSettings

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationJSON).
		SetHeader("Content-Type", constants.ApplicationJSON).
		SetBody(request).
		SetResult(&result).
		Put(endpoint)
	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}
