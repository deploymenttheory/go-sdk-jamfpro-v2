package patch_policies

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"resty.dev/v3"
)

type (
	// Service handles communication with the patch policy-related Classic API methods.
	//
	// Classic API docs: https://developer.jamf.com/jamf-pro/reference/patchpolicies
	PatchPolicies struct {
		client client.Client
	}
)

// NewPatchPolicies returns a new patch policies Service backed by the provided HTTP client.
func NewPatchPolicies(client client.Client) *PatchPolicies {
	return &PatchPolicies{client: client}
}

// -----------------------------------------------------------------------------
// Classic API - Patch Policies CRUD Operations
// -----------------------------------------------------------------------------

// CreateBySoftwareTitleConfigID creates a patch policy for the specified software title configuration.
// URL: POST /JSSResource/patchpolicies/softwaretitleconfig/id/{softwaretitleconfigid}
// The target version must have a package assigned in the software title configuration, otherwise Jamf Pro returns 409.
// https://developer.jamf.com/jamf-pro/reference/createpatchpolicybysoftwaretitleconfigid
func (s *PatchPolicies) CreateBySoftwareTitleConfigID(ctx context.Context, softwareTitleConfigID int, req *RequestPatchPolicy) (*CreateUpdateResponse, *resty.Response, error) {
	if softwareTitleConfigID <= 0 {
		return nil, nil, fmt.Errorf("software title configuration ID must be a positive integer")
	}
	if req == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var result CreateUpdateResponse

	endpoint := fmt.Sprintf("%s/softwaretitleconfig/id/%d", constants.EndpointClassicPatchPolicies, softwareTitleConfigID)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetBody(req).
		SetResult(&result).
		Post(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// UpdateByID updates the specified patch policy by ID.
// URL: PUT /JSSResource/patchpolicies/id/{id}
// https://developer.jamf.com/jamf-pro/reference/updatepatchpolicybyid
func (s *PatchPolicies) UpdateByID(ctx context.Context, id int, req *RequestPatchPolicy) (*CreateUpdateResponse, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("patch policy ID must be a positive integer")
	}
	if req == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var result CreateUpdateResponse

	endpoint := fmt.Sprintf("%s/id/%d", constants.EndpointClassicPatchPolicies, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetBody(req).
		SetResult(&result).
		Put(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// DeleteByID removes the specified patch policy by ID.
// URL: DELETE /JSSResource/patchpolicies/id/{id}
// https://developer.jamf.com/jamf-pro/reference/deletepatchpolicybyid
func (s *PatchPolicies) DeleteByID(ctx context.Context, id int) (*resty.Response, error) {
	if id <= 0 {
		return nil, fmt.Errorf("patch policy ID must be a positive integer")
	}

	endpoint := fmt.Sprintf("%s/id/%d", constants.EndpointClassicPatchPolicies, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		Delete(endpoint)

	if err != nil {
		return resp, err
	}

	return resp, nil
}
