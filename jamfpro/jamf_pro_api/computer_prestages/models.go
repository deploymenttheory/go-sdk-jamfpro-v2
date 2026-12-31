package computer_prestages

// ListResponse is the response for ListV3.
type ListResponse struct {
	TotalCount int                        `json:"totalCount"`
	Results    []ResourceComputerPrestage `json:"results"`
}

// ResourceDeviceScope is the device scope for a computer prestage (GET /api/v2/computer-prestages/{id}/scope).
type ResourceDeviceScope struct {
	PrestageId  string                            `json:"prestageId"`
	Assignments []DeviceScopeSubsetAssignmentItem `json:"assignments"`
	VersionLock int                               `json:"versionLock"`
}

// ReplaceDeviceScopeRequest is the request body for ReplaceDeviceScopeByIDV2 (PUT /api/v2/computer-prestages/{id}/scope).
type ReplaceDeviceScopeRequest struct {
	SerialNumbers []string `json:"serialNumbers"`
	VersionLock   int      `json:"versionLock"`
}

// AddDeviceScopeRequest is the request body for AddDeviceScopeByIDV2 (POST /api/v2/computer-prestages/{id}/scope).
type AddDeviceScopeRequest struct {
	SerialNumbers []string `json:"serialNumbers"`
	VersionLock   int      `json:"versionLock"`
}

// RemoveDeviceScopeRequest is the request body for RemoveDeviceScopeByIDV2 (POST /api/v2/computer-prestages/{id}/scope/delete-multiple).
type RemoveDeviceScopeRequest struct {
	SerialNumbers []string `json:"serialNumbers"`
	VersionLock   int      `json:"versionLock"`
}

// AllDeviceScopeResponse is the response for GetAllDeviceScopeV2 (GET /api/v2/computer-prestages/scope).
type AllDeviceScopeResponse struct {
	Prestages []ResourceDeviceScope `json:"prestages"`
}

// DeviceScopeSubsetAssignmentItem represents an assignment within the prestage scope.
type DeviceScopeSubsetAssignmentItem struct {
	SerialNumber   string `json:"serialNumber"`
	AssignmentDate string `json:"assignmentDate"`
	UserAssigned   string `json:"userAssigned"`
}

// CreateResponse is the response for CreateV3 (id and href).
type CreateResponse struct {
	ID   string `json:"id"`
	Href string `json:"href"`
}

// ResourceComputerPrestage represents a computer prestage (v3 API).
// Fields without omitempty are sent when blank or zero, so that an update can clear them.
// The omitzero lists are sent when empty but left out when nil.
type ResourceComputerPrestage struct {
	ID                                             string                `json:"id"`
	VersionLock                                    int                   `json:"versionLock"`
	DisplayName                                    string                `json:"displayName,omitempty"`
	Mandatory                                      *bool                 `json:"mandatory,omitempty"`
	MDMRemovable                                   *bool                 `json:"mdmRemovable,omitempty"`
	SupportPhoneNumber                             string                `json:"supportPhoneNumber"`
	SupportEmailAddress                            string                `json:"supportEmailAddress"`
	Department                                     string                `json:"department"`
	DefaultPrestage                                *bool                 `json:"defaultPrestage,omitempty"`
	EnrollmentSiteId                               string                `json:"enrollmentSiteId,omitempty"`
	KeepExistingSiteMembership                     *bool                 `json:"keepExistingSiteMembership,omitempty"`
	KeepExistingLocationInformation                *bool                 `json:"keepExistingLocationInformation,omitempty"`
	RequireAuthentication                          *bool                 `json:"requireAuthentication,omitempty"`
	AuthenticationPrompt                           string                `json:"authenticationPrompt"`
	PreventActivationLock                          *bool                 `json:"preventActivationLock,omitempty"`
	EnableDeviceBasedActivationLock                *bool                 `json:"enableDeviceBasedActivationLock,omitempty"`
	DeviceEnrollmentProgramInstanceId              string                `json:"deviceEnrollmentProgramInstanceId"`
	SkipSetupItems                                 *SkipSetupItems       `json:"skipSetupItems,omitempty"`
	LocationInformation                            LocationInformation   `json:"locationInformation,omitempty"`
	PurchasingInformation                          PurchasingInformation `json:"purchasingInformation,omitempty"`
	AnchorCertificates                             []string              `json:"anchorCertificates,omitempty"`
	EnrollmentCustomizationId                      string                `json:"enrollmentCustomizationId,omitempty"`
	Language                                       string                `json:"language,omitempty"`
	Region                                         string                `json:"region,omitempty"`
	AutoAdvanceSetup                               *bool                 `json:"autoAdvanceSetup,omitempty"`
	InstallProfilesDuringSetup                     *bool                 `json:"installProfilesDuringSetup,omitempty"`
	PrestageInstalledProfileIds                    []string              `json:"prestageInstalledProfileIds,omitzero"`
	CustomPackageIds                               []string              `json:"customPackageIds,omitzero"`
	CustomPackageDistributionPointId               string                `json:"customPackageDistributionPointId,omitempty"`
	EnableRecoveryLock                             *bool                 `json:"enableRecoveryLock,omitempty"`
	RecoveryLockPasswordType                       string                `json:"recoveryLockPasswordType,omitempty"`
	RecoveryLockPassword                           string                `json:"recoveryLockPassword,omitempty"`
	RotateRecoveryLockPassword                     *bool                 `json:"rotateRecoveryLockPassword,omitempty"`
	PrestageMinimumOsTargetVersionType             string                `json:"prestageMinimumOsTargetVersionType,omitempty"`
	MinimumOsSpecificVersion                       string                `json:"minimumOsSpecificVersion,omitempty"`
	ProfileUuid                                    string                `json:"profileUuid,omitempty"`
	SiteId                                         string                `json:"siteId,omitempty"`
	AccountSettings                                *AccountSettings      `json:"accountSettings,omitempty"`
	Enabled                                        *bool                 `json:"enabled,omitempty"`
	SsoForEnrollmentEnabled                        *bool                 `json:"ssoForEnrollmentEnabled,omitempty"`
	SsoBypassAllowed                               *bool                 `json:"ssoBypassAllowed,omitempty"`
	SsoEnabled                                     *bool                 `json:"ssoEnabled,omitempty"`
	SsoForMacOsSelfServiceEnabled                  *bool                 `json:"ssoForMacOsSelfServiceEnabled,omitempty"`
	TokenExpirationDisabled                        *bool                 `json:"tokenExpirationDisabled,omitempty"`
	UserAttributeEnabled                           *bool                 `json:"userAttributeEnabled,omitempty"`
	UserAttributeName                              string                `json:"userAttributeName,omitempty"`
	UserMapping                                    string                `json:"userMapping,omitempty"`
	EnrollmentSsoForAccountDrivenEnrollmentEnabled *bool                 `json:"enrollmentSsoForAccountDrivenEnrollmentEnabled,omitempty"`
	GroupEnrollmentAccessEnabled                   *bool                 `json:"groupEnrollmentAccessEnabled,omitempty"`
	GroupAttributeName                             string                `json:"groupAttributeName,omitempty"`
	GroupRdnKey                                    string                `json:"groupRdnKey,omitempty"`
	GroupEnrollmentAccessName                      string                `json:"groupEnrollmentAccessName,omitempty"`
	IdpProviderType                                string                `json:"idpProviderType,omitempty"`
	OtherProviderTypeName                          string                `json:"otherProviderTypeName,omitempty"`
	MetadataSource                                 string                `json:"metadataSource,omitempty"`
	SessionTimeout                                 int                   `json:"sessionTimeout,omitempty"`
	DeviceType                                     string                `json:"deviceType,omitempty"`
	OnboardingItems                                []OnboardingItem      `json:"onboardingItems,omitempty"`
	PssoEnabled                                    *bool                 `json:"pssoEnabled,omitempty"`
	PlatformSsoAppBundleId                         string                `json:"platformSsoAppBundleId,omitempty"`
	PssoConfigProfileId                            string                `json:"pssoConfigProfileId,omitempty"`
	ManifestUrl                                    string                `json:"manifestUrl,omitempty"`
	ProfileUrl                                     string                `json:"profileUrl,omitempty"`
}

// SkipSetupItems represents skip setup items subset.
type SkipSetupItems struct {
	Biometric                 *bool `json:"Biometric,omitempty"`
	TermsOfAddress            *bool `json:"TermsOfAddress,omitempty"`
	FileVault                 *bool `json:"FileVault,omitempty"`
	ICloudDiagnostics         *bool `json:"iCloudDiagnostics,omitempty"`
	Diagnostics               *bool `json:"Diagnostics,omitempty"`
	Accessibility             *bool `json:"Accessibility,omitempty"`
	AppleID                   *bool `json:"AppleID,omitempty"`
	ScreenTime                *bool `json:"ScreenTime,omitempty"`
	Siri                      *bool `json:"Siri,omitempty"`
	DisplayTone               *bool `json:"DisplayTone,omitempty"`
	Restore                   *bool `json:"Restore,omitempty"`
	Appearance                *bool `json:"Appearance,omitempty"`
	Privacy                   *bool `json:"Privacy,omitempty"`
	Payment                   *bool `json:"Payment,omitempty"`
	Registration              *bool `json:"Registration,omitempty"`
	TOS                       *bool `json:"TOS,omitempty"`
	ICloudStorage             *bool `json:"iCloudStorage,omitempty"`
	Location                  *bool `json:"Location,omitempty"`
	Intelligence              *bool `json:"Intelligence,omitempty"`
	EnableLockdownMode        *bool `json:"EnableLockdownMode,omitempty"`
	Welcome                   *bool `json:"Welcome,omitempty"`
	Wallpaper                 *bool `json:"Wallpaper,omitempty"`
	SoftwareUpdate            *bool `json:"SoftwareUpdate,omitempty"`
	AdditionalPrivacySettings *bool `json:"AdditionalPrivacySettings,omitempty"`
	OSShowcase                *bool `json:"OSShowcase,omitempty"`
}

// LocationInformation represents location information subset.
type LocationInformation struct {
	ID           string `json:"id"`
	VersionLock  int    `json:"versionLock"`
	Username     string `json:"username"`
	Realname     string `json:"realname"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Room         string `json:"room"`
	Position     string `json:"position"`
	DepartmentId string `json:"departmentId"`
	BuildingId   string `json:"buildingId"`
}

// PurchasingInformation represents purchasing information subset.
type PurchasingInformation struct {
	ID                string `json:"id"`
	VersionLock       int    `json:"versionLock"`
	Leased            *bool  `json:"leased"`
	Purchased         *bool  `json:"purchased"`
	AppleCareId       string `json:"appleCareId"`
	PONumber          string `json:"poNumber"`
	Vendor            string `json:"vendor"`
	PurchasePrice     string `json:"purchasePrice"`
	LifeExpectancy    int    `json:"lifeExpectancy"`
	PurchasingAccount string `json:"purchasingAccount"`
	PurchasingContact string `json:"purchasingContact"`
	LeaseDate         string `json:"leaseDate"`
	PODate            string `json:"poDate"`
	WarrantyDate      string `json:"warrantyDate"`
}

// AccountSettings represents account settings subset.
type AccountSettings struct {
	ID                                      string `json:"id,omitempty"`
	VersionLock                             int    `json:"versionLock"`
	PayloadConfigured                       *bool  `json:"payloadConfigured,omitempty"`
	LocalAdminAccountEnabled                *bool  `json:"localAdminAccountEnabled,omitempty"`
	AdminUsername                           string `json:"adminUsername,omitempty"`
	AdminPassword                           string `json:"adminPassword,omitempty"`
	HiddenAdminAccount                      *bool  `json:"hiddenAdminAccount,omitempty"`
	LocalUserManaged                        *bool  `json:"localUserManaged,omitempty"`
	UserAccountType                         string `json:"userAccountType"`
	PrefillPrimaryAccountInfoFeatureEnabled *bool  `json:"prefillPrimaryAccountInfoFeatureEnabled,omitempty"`
	PrefillType                             string `json:"prefillType,omitempty"`
	PrefillAccountFullName                  string `json:"prefillAccountFullName"`
	PrefillAccountUserName                  string `json:"prefillAccountUserName"`
	PreventPrefillInfoFromModification      *bool  `json:"preventPrefillInfoFromModification,omitempty"`
}

// OnboardingItem represents an onboarding item.
type OnboardingItem struct {
	SelfServiceEntityType string `json:"selfServiceEntityType,omitempty"`
	ID                    string `json:"id,omitempty"`
	EntityId              string `json:"entityId,omitempty"`
	Priority              int    `json:"priority,omitempty"`
}

// VersionLocker implementations for version_locking.VersionLocker interface.
// These allow the version_locking helpers to propagate versionLock values
// across GET → PUT/DELETE workflows without requiring callers to manage locks
// manually in "by name" and similar convenience flows.

func (r *ResourceComputerPrestage) GetVersionLock() int     { return r.VersionLock }
func (r *ResourceComputerPrestage) SetVersionLock(lock int) { r.VersionLock = lock }

func (r *ResourceDeviceScope) GetVersionLock() int     { return r.VersionLock }
func (r *ResourceDeviceScope) SetVersionLock(lock int) { r.VersionLock = lock }

func (r *ReplaceDeviceScopeRequest) GetVersionLock() int     { return r.VersionLock }
func (r *ReplaceDeviceScopeRequest) SetVersionLock(lock int) { r.VersionLock = lock }

func (r *AddDeviceScopeRequest) GetVersionLock() int     { return r.VersionLock }
func (r *AddDeviceScopeRequest) SetVersionLock(lock int) { r.VersionLock = lock }

func (r *RemoveDeviceScopeRequest) GetVersionLock() int     { return r.VersionLock }
func (r *RemoveDeviceScopeRequest) SetVersionLock(lock int) { r.VersionLock = lock }

func (l *LocationInformation) GetVersionLock() int     { return l.VersionLock }
func (l *LocationInformation) SetVersionLock(lock int) { l.VersionLock = lock }

func (p *PurchasingInformation) GetVersionLock() int     { return p.VersionLock }
func (p *PurchasingInformation) SetVersionLock(lock int) { p.VersionLock = lock }

func (a *AccountSettings) GetVersionLock() int     { return a.VersionLock }
func (a *AccountSettings) SetVersionLock(lock int) { a.VersionLock = lock }
