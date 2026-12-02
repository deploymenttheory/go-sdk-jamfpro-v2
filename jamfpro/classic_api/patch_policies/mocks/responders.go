package mocks

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/mocks"
)

type PatchPoliciesMock struct {
	*mocks.GenericMock
}

func NewPatchPoliciesMock() *PatchPoliciesMock {
	return &PatchPoliciesMock{
		GenericMock: mocks.NewXMLMock("PatchPoliciesMock"),
	}
}

func (m *PatchPoliciesMock) RegisterMocks() {
	m.RegisterCreateMock()
	m.RegisterUpdateByIDMock()
	m.RegisterDeleteByIDMock()
}

func (m *PatchPoliciesMock) RegisterErrorMocks() {
	m.RegisterConflictErrorMock()
	m.RegisterNotFoundErrorMock()
}

func (m *PatchPoliciesMock) RegisterCreateMock() {
	m.Register("POST", "/JSSResource/patchpolicies/softwaretitleconfig/id/1", 201, "validate_create_patch_policy.xml")
}

func (m *PatchPoliciesMock) RegisterUpdateByIDMock() {
	m.Register("PUT", "/JSSResource/patchpolicies/id/1", 201, "validate_update_patch_policy.xml")
}

func (m *PatchPoliciesMock) RegisterDeleteByIDMock() {
	m.Register("DELETE", "/JSSResource/patchpolicies/id/1", 200, "")
}

func (m *PatchPoliciesMock) RegisterConflictErrorMock() {
	m.RegisterError("POST", "/JSSResource/patchpolicies/softwaretitleconfig/id/1", 409, "error_conflict.xml", "Jamf Pro Classic API error (409): No packages are associated for target version")
}

func (m *PatchPoliciesMock) RegisterNotFoundErrorMock() {
	m.RegisterError("PUT", "/JSSResource/patchpolicies/id/999", 404, "error_not_found.xml", "Jamf Pro Classic API error (404): Resource not found")
}
