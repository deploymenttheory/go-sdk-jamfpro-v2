package classic_api

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	acc "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/acceptance"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/patch_policies"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// TestAcceptance_PatchPolicies_lifecycle exercises Create → Update → Delete.
// Reads are not covered here: the Jamf Pro API patch_policies package owns them.
// =============================================================================

func TestAcceptance_PatchPolicies_lifecycle(t *testing.T) {
	acc.RequireClient(t)

	svc := acc.Client.ClassicAPI.PatchPolicies
	ctx := context.Background()

	// ------------------------------------------------------------------
	// 1. Pre-check: find a configuration with a package assigned
	// ------------------------------------------------------------------
	acc.LogTestStage(t, "Pre-check", "Looking for a patch software title configuration with a package assigned")

	ctx0, cancel0 := context.WithTimeout(ctx, acc.Config.RequestTimeout)
	defer cancel0()

	configs, _, err := acc.Client.JamfProAPI.PatchSoftwareTitleConfigurations.ListV3(ctx0)
	require.NoError(t, err, "ListV3 should not return an error")
	require.NotNil(t, configs)

	var configIDStr, targetVersion string
	for _, cfg := range *configs {
		if len(cfg.Packages) > 0 {
			configIDStr = cfg.ID
			targetVersion = cfg.Packages[0].Version
			break
		}
	}
	if configIDStr == "" {
		t.Skip("No patch software title configuration with a package assigned - cannot create a patch policy")
	}

	configID, err := strconv.Atoi(configIDStr)
	require.NoError(t, err, "configuration ID should be numeric")

	// ------------------------------------------------------------------
	// 2. Create
	// ------------------------------------------------------------------
	policyName := acc.UniqueName("sdkv2_acc_patch-policy")
	acc.LogTestStage(t, "Create", "Creating patch policy name=%q for configuration ID=%d version=%q", policyName, configID, targetVersion)

	req := &patch_policies.RequestPatchPolicy{
		General: patch_policies.General{
			Name:               policyName,
			Enabled:            false,
			TargetVersion:      targetVersion,
			DistributionMethod: "selfservice",
		},
		Scope: patch_policies.Scope{AllComputers: false},
		UserInteraction: patch_policies.UserInteraction{
			InstallButtonText:      "Update",
			SelfServiceDescription: "acceptance test",
		},
		SoftwareTitleConfigurationID: configID,
	}

	ctx1, cancel1 := context.WithTimeout(ctx, acc.Config.RequestTimeout)
	defer cancel1()

	created, createResp, err := svc.CreateBySoftwareTitleConfigID(ctx1, configID, req)
	require.NoError(t, err, "CreateBySoftwareTitleConfigID should not return an error")
	require.NotNil(t, created)
	require.NotNil(t, createResp)
	assert.Equal(t, 201, createResp.StatusCode())
	require.Positive(t, created.ID, "created patch policy ID should be a positive integer")

	policyID := created.ID
	acc.LogTestSuccess(t, "Patch policy created with ID=%d name=%q", policyID, policyName)

	acc.Cleanup(t, func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, delErr := svc.DeleteByID(cleanupCtx, policyID)
		acc.LogCleanupDeleteError(t, "patch policy", fmt.Sprintf("%d", policyID), delErr)
	})

	// ------------------------------------------------------------------
	// 3. Update
	// ------------------------------------------------------------------
	acc.LogTestStage(t, "UpdateByID", "Updating patch policy ID=%d", policyID)

	req.UserInteraction.SelfServiceDescription = "acceptance test updated"

	ctx2, cancel2 := context.WithTimeout(ctx, acc.Config.RequestTimeout)
	defer cancel2()

	updated, updateResp, err := svc.UpdateByID(ctx2, policyID, req)
	require.NoError(t, err, "UpdateByID should not return an error")
	require.NotNil(t, updated)
	require.NotNil(t, updateResp)
	assert.Equal(t, 201, updateResp.StatusCode())
	assert.Equal(t, policyID, updated.ID)
	acc.LogTestSuccess(t, "Patch policy ID=%d updated", updated.ID)

	// ------------------------------------------------------------------
	// 4. Delete
	// ------------------------------------------------------------------
	acc.LogTestStage(t, "DeleteByID", "Deleting patch policy ID=%d", policyID)

	ctx3, cancel3 := context.WithTimeout(ctx, acc.Config.RequestTimeout)
	defer cancel3()

	deleteResp, err := svc.DeleteByID(ctx3, policyID)
	require.NoError(t, err, "DeleteByID should not return an error")
	require.NotNil(t, deleteResp)
	assert.Equal(t, 200, deleteResp.StatusCode())
	acc.LogTestSuccess(t, "Patch policy ID=%d deleted", policyID)
}

// =============================================================================
// TestAcceptance_PatchPolicies_validation_errors checks client-side validation;
// no request reaches the server.
// =============================================================================

func TestAcceptance_PatchPolicies_validation_errors(t *testing.T) {
	acc.RequireClient(t)

	svc := acc.Client.ClassicAPI.PatchPolicies
	ctx := context.Background()

	t.Run("CreateBySoftwareTitleConfigID zero ID", func(t *testing.T) {
		result, resp, err := svc.CreateBySoftwareTitleConfigID(ctx, 0, &patch_policies.RequestPatchPolicy{})
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "software title configuration ID must be a positive integer")
	})

	t.Run("CreateBySoftwareTitleConfigID nil request", func(t *testing.T) {
		result, resp, err := svc.CreateBySoftwareTitleConfigID(ctx, 1, nil)
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "request is required")
	})

	t.Run("UpdateByID zero ID", func(t *testing.T) {
		result, resp, err := svc.UpdateByID(ctx, 0, &patch_policies.RequestPatchPolicy{})
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "patch policy ID must be a positive integer")
	})

	t.Run("UpdateByID nil request", func(t *testing.T) {
		result, resp, err := svc.UpdateByID(ctx, 1, nil)
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "request is required")
	})

	t.Run("DeleteByID zero ID", func(t *testing.T) {
		resp, err := svc.DeleteByID(ctx, 0)
		require.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "patch policy ID must be a positive integer")
	})
}
