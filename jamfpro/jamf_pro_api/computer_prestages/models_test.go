package computer_prestages

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Jamf Pro answers 400 FIELD_REQUIRED when one of these is left out.
func TestUnit_ComputerPrestages_EmptyLocationAndPurchasingFieldsAreSent(t *testing.T) {
	body, err := json.Marshal(ResourceComputerPrestage{})
	require.NoError(t, err)
	var got struct {
		LocationInformation   map[string]any `json:"locationInformation"`
		PurchasingInformation map[string]any `json:"purchasingInformation"`
	}
	require.NoError(t, json.Unmarshal(body, &got))
	for _, key := range []string{"username", "realname", "phone", "email", "room", "position", "versionLock"} {
		require.Contains(t, got.LocationInformation, key)
	}
	for _, key := range []string{"appleCareId", "poNumber", "vendor", "purchasePrice", "lifeExpectancy", "purchasingAccount", "purchasingContact", "versionLock"} {
		require.Contains(t, got.PurchasingInformation, key)
	}
}

func TestUnit_ComputerPrestages_PrefillTypeUnknownIsAccepted(t *testing.T) {
	require.NoError(t, validatePrefillType("UNKNOWN"))
}

func TestUnit_ComputerPrestages_BlankValuesAreSent(t *testing.T) {
	body, err := json.Marshal(ResourceComputerPrestage{
		PrestageInstalledProfileIds: []string{},
		CustomPackageIds:            []string{},
		AccountSettings:             &AccountSettings{},
	})
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(body, &got))

	for _, key := range []string{"id", "supportPhoneNumber", "supportEmailAddress", "department", "authenticationPrompt", "deviceEnrollmentProgramInstanceId"} {
		require.Equal(t, "", got[key], key)
	}
	require.Equal(t, []any{}, got["prestageInstalledProfileIds"])
	require.Equal(t, []any{}, got["customPackageIds"])
	require.Equal(t, float64(0), got["versionLock"])
	require.Equal(t, map[string]any{"versionLock": float64(0), "userAccountType": "", "prefillAccountFullName": "", "prefillAccountUserName": ""}, got["accountSettings"])
}
