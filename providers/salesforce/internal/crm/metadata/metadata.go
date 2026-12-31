package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/composite"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

var ErrPermissionSetUpsert = errors.New("metadata: upsert PermissionSet failed")

func (a *Strategy) ListObjectMetadata(ctx context.Context,
	objectNames []string,
) (*common.ListObjectMetadataResult, error) {
	requests := make([]composite.Request, len(objectNames))

	// Construct describe requests for each object name
	for idx, objectName := range objectNames {
		describeObjectURL, err := a.base.GetRelativeUrlSobjectsDescribe(objectName)
		if err != nil {
			return nil, err
		}

		requests[idx] = composite.Request{
			Method:      "GET",
			URL:         describeObjectURL.String(),
			ReferenceId: objectName,
		}
	}

	// If we fail to fetch metadata for one object, we don't want to fail the entire request.
	responses, err := composite.DoRequests(ctx, a.base, requests, false)
	if err != nil {
		return nil, fmt.Errorf("error fetching Salesforce fields: %w", err)
	}

	// Construct map of object names to object metadata
	return constructResponseMap(responses)
}

// constructResponseMap constructs a map of object names to object metadata from the composite response.
func constructResponseMap(responses []composite.Response) (*common.ListObjectMetadataResult, error) {
	// Construct map of object names to object metadata
	objectsMap := common.NewListObjectMetadataResult()

	for _, subRes := range responses {
		result := &describeSObjectResult{}

		err := json.Unmarshal(subRes.Body, result)
		if err != nil {
			// If one of the sub-requests of the composite request fails, then subRes.Body will look like:
			// "[{\"errorCode\":\"NOT_FOUND\",\"message\":\"The requested resource does not exist\"}]"
			// which will fail the json.Unmarshall
			objectsMap.Errors[strings.ToLower(subRes.ReferenceId)] = fmt.Errorf(
				"%w: %s", ErrCannotReadMetadata, string(subRes.Body),
			)
		} else {
			objectMetadata := common.NewObjectMetadata(
				result.Label, result.transformToFields(),
			)
			objectMetadata.AddFieldMetadata(core.SoqlSelectAllFields, common.FieldMetadata{
				DisplayName:  "All fields",
				ValueType:    common.ValueTypeOther,
				ProviderType: "none",
				ReadOnly:     new(true),
			})

			objectName := strings.ToLower(result.Name)
			objectsMap.Result[objectName] = *objectMetadata
		}
	}

	return objectsMap, nil
}

// UpsertMetadata creates or updates the definition of custom fields in Salesforce.
//
// This method uses the Salesforce Metadata API to synchronize custom field definitions,
// and ensures that any *optional* fields (those not automatically visible to users)
// receive appropriate FieldPermissions through the Ampersand-managed Permission Set.
//
// Reference:
//
//	https://developer.salesforce.com/docs/atlas.en-us.api_meta.meta/api_meta/meta_upsertMetadata.htm
//
// Behavior summary:
//  1. Calls upsertCustomFields to create or update field definitions.
//  2. If optional fields were created, retrieves the existing field permissions.
//  3. Merges existing and new permissions into a combined permission map.
//  4. Upserts the Ampersand Permission Set to include new permissions.
//  5. Ensures the current user is assigned to that Permission Set.
//
// Optional fields in Salesforce are *not visible to any profile or user by default*.
// This function guarantees those fields are accessible after creation.
func (a *Strategy) UpsertMetadata(
	ctx context.Context, params *common.UpsertMetadataParams,
) (*common.UpsertMetadataResult, error) {
	if err := params.ValidateParams(); err != nil {
		return nil, err
	}

	// ---
	// The comments below starting with [Current state] indicate the Salesforce data state
	// and the side effects of each step at that *exit point*.
	// Rerunning UpsertMetadata will safely resume progress.
	// ---

	// Step 1: Create or update all custom fields.
	result, optionalFields, err := a.upsertCustomFields(ctx, params)
	if err != nil {
		return nil, err // [Current state]: Fields upserted, but optional ones remain invisible.
	}

	// Step 2: If there are no optional fields, no permission updates are needed.
	if len(optionalFields) == 0 {
		return result, nil
	}

	// Step 3: Fetch the existing FieldPermissions defined in the Ampersand Permission Set.
	existingFieldPermissions, err := a.fetchFieldPermissions(ctx)
	if err != nil {
		return nil, err // [Current state]: Fields upserted, but optional ones remain invisible.
	}

	// Step 4: Merge new optional field permissions with the existing set.
	// This ensures existing permissions are preserved and new fields are appended.
	combinedPermissions := datautils.MergeMaps(
		existingFieldPermissions,
		optionalFields,
	)

	// Step 5: Upsert the Ampersand Permission Set with the combined permissions.
	if err = a.upsertPermissionSet(ctx, combinedPermissions); err != nil {
		return nil, err // [Current state]: Fields upserted, but optional ones remain invisible.
	}

	// Step 6: Retrieve IDs required to assign the Permission Set to the current user.
	permissionSetID, err := a.fetchPermissionSetID(ctx)
	if err != nil {
		return nil, err // [Current state]: Fields upserted and permission set has new + old field permissions.
	}

	userID, err := a.fetchUserID(ctx)
	if err != nil {
		return nil, err // [Current state]: Fields upserted and permission set has new + old field permissions.
	}

	// Step 7: Assign the Ampersand-managed Permission Set to the current user,
	// ensuring access to all optional fields that were just created.
	if err = a.assignPermissionSetToUser(ctx, userID, permissionSetID); err != nil {
		return nil, err // [Current state]: Fields upserted and permission set has new + old field permissions.
	}

	// [Current state]: Fields upserted, permission set updated, and current user is assigned to the permission set.
	return result, nil
}

// DeleteMetadata deletes custom field definitions in Salesforce.
//
// Reference:
//
//	https://developer.salesforce.com/docs/atlas.en-us.api_meta.meta/api_meta/meta_deleteMetadata.htm
func (a *Strategy) DeleteMetadata(
	ctx context.Context, params *common.DeleteMetadataParams,
) (*common.DeleteMetadataResult, error) {
	if err := params.ValidateParams(); err != nil {
		return nil, err
	}

	payload := NewDeleteCustomFieldsPayload(params)

	response, err := performMetadataAPICall[DeleteMetadataResponse](ctx, a, payload)
	if err != nil {
		return nil, err
	}

	for _, result := range response.Response.Results {
		if !result.Success {
			errorMessages := make([]string, len(result.Errors))
			for i, e := range result.Errors {
				errorMessages[i] = e.Message
			}

			joined := strings.Join(errorMessages, "; ")

			// If the field doesn't exist, log and continue rather than failing.
			if strings.Contains(joined, "no CustomField named") ||
				strings.Contains(joined, "does not exist or is not accessible") {
				slog.Warn("Field already deleted or does not exist, skipping",
					"fullName", result.FullName, "errors", joined)

				continue
			}

			return nil, fmt.Errorf("%w: failed to delete %s: %s",
				common.ErrBadRequest, result.FullName, joined)
		}
	}

	return &common.DeleteMetadataResult{
		Success: true,
	}, nil
}

func (a *Strategy) upsertCustomFields(
	ctx context.Context, params *common.UpsertMetadataParams,
) (*common.UpsertMetadataResult, FieldPermissions, error) {
	payload, err := NewCustomFieldsPayload(params)
	if err != nil {
		return nil, nil, err
	}

	response, err := performMetadataAPICall[UpsertMetadataResponse](ctx, a, payload)
	if err != nil {
		return nil, nil, err
	}

	result, err := transformResponseToResult(response)
	if err != nil {
		return nil, nil, err
	}

	return result, payload.getOptionalFields(), nil
}

func (a *Strategy) fetchFieldPermissions(ctx context.Context) (FieldPermissions, error) {
	payload := NewReadPermissionSetPayload()

	permissionSetBody, err := performMetadataAPICall[PermissionSetResponse](ctx, a, payload)
	if err != nil {
		return nil, err
	}

	return permissionSetBody.GetFieldPermissions(), nil
}

func (a *Strategy) upsertPermissionSet(ctx context.Context, permissions FieldPermissions) error {
	payload := NewPermissionSetPayload(permissions)

	response, err := performMetadataAPICall[UpsertMetadataResponse](ctx, a, payload)
	if err != nil {
		return err
	}

	// Validate that PermissionSet was successfully created/updated.
	success := false

	var sfErrors []Error

	for _, result := range response.Response.Results {
		if result.FullName == DefaultPermissionSetName {
			success = result.Success
			sfErrors = result.Errors
		}
	}

	if !success {
		// Include the Salesforce-reported errors so the reason is visible in logs.
		return fmt.Errorf("%w: failed for %s: %+v", ErrPermissionSetUpsert, DefaultPermissionSetName, sfErrors)
	}

	return nil
}
