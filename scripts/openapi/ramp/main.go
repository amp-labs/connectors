package main

import (
	_ "embed"
	"log/slog"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/internal/staticschema"
	"github.com/amp-labs/connectors/providers/ramp/metadata"
	utilsopenapi "github.com/amp-labs/connectors/scripts/openapi/utils"
	"github.com/amp-labs/connectors/tools/fileconv/api3"
	"github.com/amp-labs/connectors/tools/scrapper"
)

//go:embed developer-api.json
var apiFile []byte // nolint:gochecknoglobals

var (
	// objectEndpoints maps URL paths to object names only for multi-segment paths
	// where the last segment alone is ambiguous. Object names are the full path
	// after /developer/v1/, preserving hyphens and slashes as-is.
	objectEndpoints = map[string]string{ // nolint:gochecknoglobals
		"/developer/v1/bills/drafts":         "bills/drafts",
		"/developer/v1/audit-logs/events":    "audit-logs/events",
		"/developer/v1/accounting/accounts":  "accounting/accounts",
		"/developer/v1/accounting/vendors":   "accounting/vendors",
		"/developer/v1/accounting/fields":    "accounting/fields",
		"/developer/v1/accounting/tax/rates": "accounting/tax/rates",
		"/developer/v1/cards/physical":       "cards/physical",
		"/developer/v1/cards/virtual":        "cards/virtual",
		"/developer/v1/banking/accounts":     "banking/accounts",
		"/developer/v1/billing/statements":   "billing/statements",
	}

	// displayNameOverride supplies human-readable names for object names that
	// contain slashes, which the default title-case processor cannot handle.
	displayNameOverride = map[string]string{ // nolint:gochecknoglobals
		"bills/drafts":         "Bill Drafts",
		"accounting/accounts":  "Accounting Accounts",
		"accounting/vendors":   "Accounting Vendors",
		"accounting/fields":    "Accounting Fields",
		"accounting/tax/rates": "Accounting Tax Rates",
		"cards/physical":       "Physical Cards",
		"cards/virtual":        "Virtual Cards",
		"banking/accounts":     "Banking Accounts",
		"billing/statements":   "Billing Statements",
	}

	// allowPaths is the exhaustive list of Ramp API endpoints included in this connector.
	// audit_logs and trips are excluded here because their OpenAPI spec has a doubly-nested
	// array bug; they are added manually below. cards and limits are also added manually
	// because Ramp removed them from the published spec.
	allowPaths = []string{ // nolint:gochecknoglobals
		"/developer/v1/transactions",
		"/developer/v1/users",
		"/developer/v1/cards/physical",
		"/developer/v1/cards/virtual",
		"/developer/v1/departments",
		"/developer/v1/locations",
		"/developer/v1/vendors",
		"/developer/v1/funds",
		"/developer/v1/payments",
		"/developer/v1/banking/accounts",
		"/developer/v1/billing/statements",
		"/developer/v1/accounting/tax/rates",
		"/developer/v1/reimbursements",
		"/developer/v1/bills",
		"/developer/v1/bills/drafts",
		"/developer/v1/receipts",
		"/developer/v1/spend-programs",
		"/developer/v1/statements",
		"/developer/v1/transfers",
		"/developer/v1/cashbacks",
		"/developer/v1/merchants",
		"/developer/v1/entities",
		"/developer/v1/bank-accounts",
		"/developer/v1/purchase-orders",
		"/developer/v1/item-receipts",
		"/developer/v1/repayments",
		"/developer/v1/memos",
		"/developer/v1/unified-requests",
		"/developer/v1/accounting/accounts",
		"/developer/v1/accounting/vendors",
		"/developer/v1/accounting/fields",
	}
)

func main() {
	fileManager := api3.NewOpenapiFileManager[any](apiFile)

	explorer, err := fileManager.GetExplorer(
		api3.WithDisplayNamePostProcessors(
			api3.CamelCaseToSpaceSeparated,
			api3.CapitalizeFirstLetterEveryWord,
		),
	)

	goutils.MustBeNil(err)

	readObjects, err := explorer.ReadObjectsGet(
		api3.NewAllowPathStrategy(allowPaths),
		objectEndpoints,
		displayNameOverride,
		// All Ramp paginated list responses return items under the "data" key.
		// unified-requests is a direct array response; DataObjectLocator is not
		// consulted for array-typed schemas, so it is safe to use here universally.
		api3.DataObjectLocator,
	)

	goutils.MustBeNil(err)

	schemas := staticschema.NewMetadata[staticschema.FieldMetadataMapV2]()
	registry := datautils.NamedLists[string]{}

	for _, object := range readObjects {
		if object.Problem != nil {
			slog.Error("schema not extracted",
				"objectName", object.ObjectName,
				"error", object.Problem,
			)
		}

		for _, field := range object.Fields {
			schemas.Add("", object.ObjectName, object.DisplayName, object.URLPath, object.ResponseKey,
				utilsopenapi.ConvertMetadataFieldToFieldMetadataMapV2(field), nil, object.Custom)
		}

		for _, queryParam := range object.QueryParams {
			registry.Add(queryParam, object.ObjectName)
		}
	}

	// audit-logs/events, trips and vendors/credits have a doubly-nested array in the Ramp OpenAPI spec
	// (data: array of array of Resource), which the explorer cannot process.
	// Their fields are added manually from the component schemas.
	addManualObject(schemas, "audit-logs/events", "Audit Logs", auditLogFields)
	addManualObject(schemas, "trips", "Trips", tripFields)
	addManualObject(schemas, "vendors/credits", "Vendor Credits", vendorCreditFields)

	// cards and limits are no longer in Ramp's published OpenAPI spec; see cardFields and limitFields.
	addManualObject(schemas, "cards", "Cards", cardFields)
	addManualObject(schemas, "limits", "Limits", limitFields)

	goutils.MustBeNil(metadata.FileManager.SaveSchemas(schemas))
	goutils.MustBeNil(metadata.FileManager.SaveQueryParamStats(scrapper.CalculateQueryParamStats(registry)))

	slog.Info("Completed.")
}

// addManualObject registers an object whose fields are defined by hand rather than extracted from the spec.
// Every Ramp list endpoint lives under /developer/v1/<objectName> and returns records under "data".
func addManualObject(
	schemas *staticschema.Metadata[staticschema.FieldMetadataMapV2, any],
	objectName, displayName string,
	fields staticschema.FieldMetadataMapV2,
) {
	for fieldName, field := range fields {
		schemas.Add("", objectName, displayName, "/developer/v1/"+objectName, "data",
			staticschema.FieldMetadataMapV2{fieldName: field}, nil, nil)
	}
}

// auditLogFields holds fields for audit-logs/events (AuditLogEventResource component).
// Manually defined because the Ramp OpenAPI spec uses a doubly-nested array for data.
var auditLogFields = staticschema.FieldMetadataMapV2{ // nolint:gochecknoglobals
	"actor_details":      {DisplayName: "Actor Details", ValueType: common.ValueTypeOther, ProviderType: "object"},
	"actor_id":           {DisplayName: "Actor Id", ValueType: common.ValueTypeString, ProviderType: "string"},
	"actor_type":         {DisplayName: "Actor Type", ValueType: common.ValueTypeString, ProviderType: "string"},
	"additional_details": {DisplayName: "Additional Details", ValueType: common.ValueTypeString, ProviderType: "string"},
	"event_details":      {DisplayName: "Event Details", ValueType: common.ValueTypeOther, ProviderType: "object"},
	"event_time":         {DisplayName: "Event Time", ValueType: common.ValueTypeString, ProviderType: "string"},
	"event_type":         {DisplayName: "Event Type", ValueType: common.ValueTypeString, ProviderType: "string"},
	"id":                 {DisplayName: "Id", ValueType: common.ValueTypeString, ProviderType: "string"},
	"primary_reference":  {DisplayName: "Primary Reference", ValueType: common.ValueTypeOther, ProviderType: "object"},
	"user_details":       {DisplayName: "User Details", ValueType: common.ValueTypeOther, ProviderType: "object"},
}

// tripFields holds fields for trips (TripResource component).
// Manually defined because the Ramp OpenAPI spec uses a doubly-nested array for data.
var tripFields = staticschema.FieldMetadataMapV2{ // nolint:gochecknoglobals
	"created_at":     {DisplayName: "Created At", ValueType: common.ValueTypeString, ProviderType: "string"},
	"description":    {DisplayName: "Description", ValueType: common.ValueTypeString, ProviderType: "string"},
	"end_date":       {DisplayName: "End Date", ValueType: common.ValueTypeString, ProviderType: "string"},
	"id":             {DisplayName: "Id", ValueType: common.ValueTypeString, ProviderType: "string"},
	"length_in_days": {DisplayName: "Length In Days", ValueType: common.ValueTypeInt, ProviderType: "integer"},
	"locations":      {DisplayName: "Locations", ValueType: common.ValueTypeOther, ProviderType: "array"},
	"name":           {DisplayName: "Name", ValueType: common.ValueTypeString, ProviderType: "string"},
	"spend_events":   {DisplayName: "Spend Events", ValueType: common.ValueTypeOther, ProviderType: "array"},
	"start_date":     {DisplayName: "Start Date", ValueType: common.ValueTypeString, ProviderType: "string"},
	"status":         {DisplayName: "Status", ValueType: common.ValueTypeString, ProviderType: "string"},
	"total_spend":    {DisplayName: "Total Spend", ValueType: common.ValueTypeFloat, ProviderType: "number"},
	"travel_types":   {DisplayName: "Travel Types", ValueType: common.ValueTypeOther, ProviderType: "array"},
	"updated_at":     {DisplayName: "Updated At", ValueType: common.ValueTypeString, ProviderType: "string"},
	"user_id":        {DisplayName: "User Id", ValueType: common.ValueTypeString, ProviderType: "string"},
}

// cardFields holds fields for cards. /developer/v1/cards was removed from Ramp's published OpenAPI spec
// in favor of cards/physical and cards/virtual; the fields are kept here, as last generated,
// so existing integrations reading cards keep working.
var cardFields = staticschema.FieldMetadataMapV2{ // nolint:gochecknoglobals
	"card_program_id": {
		DisplayName:  "card_program_id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"cardholder_id": {
		DisplayName:  "cardholder_id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"cardholder_name": {
		DisplayName:  "cardholder_name",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"created_at": {
		DisplayName:  "created_at",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"display_name": {
		DisplayName:  "display_name",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"entity_id": {
		DisplayName:  "entity_id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"expiration": {
		DisplayName:  "expiration",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"fulfillment": {
		DisplayName: "fulfillment",
		ValueType:   common.ValueTypeOther,
	},
	"has_program_overridden": {
		DisplayName:  "has_program_overridden",
		ValueType:    common.ValueTypeBoolean,
		ProviderType: "boolean",
	},
	"id": {
		DisplayName:  "id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"is_physical": {
		DisplayName:  "is_physical",
		ValueType:    common.ValueTypeBoolean,
		ProviderType: "boolean",
	},
	"last_four": {
		DisplayName:  "last_four",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"spending_restrictions": {
		DisplayName: "spending_restrictions",
		ValueType:   common.ValueTypeOther,
	},
	"state": {
		DisplayName:  "state",
		ValueType:    common.ValueTypeSingleSelect,
		ProviderType: "string",
		Values: staticschema.FieldValues{
			{Value: "ACTIVE", DisplayValue: "ACTIVE"},
			{Value: "CHIP_LOCKED", DisplayValue: "CHIP_LOCKED"},
			{Value: "SUSPENDED", DisplayValue: "SUSPENDED"},
			{Value: "TERMINATED", DisplayValue: "TERMINATED"},
			{Value: "UNACTIVATED", DisplayValue: "UNACTIVATED"},
		},
	},
}

// limitFields holds fields for limits. /developer/v1/limits was removed from Ramp's published OpenAPI spec
// in favor of funds; the fields are kept here, as last generated,
// so existing integrations reading limits keep working.
var limitFields = staticschema.FieldMetadataMapV2{ // nolint:gochecknoglobals
	"balance": {
		DisplayName: "balance",
		ValueType:   common.ValueTypeOther,
	},
	"cards": {
		DisplayName:  "cards",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"created_at": {
		DisplayName:  "created_at",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"display_name": {
		DisplayName:  "display_name",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"entity_id": {
		DisplayName:  "entity_id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"has_program_overridden": {
		DisplayName:  "has_program_overridden",
		ValueType:    common.ValueTypeBoolean,
		ProviderType: "boolean",
	},
	"id": {
		DisplayName:  "id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"is_exempt_from_policy_agent": {
		DisplayName:  "is_exempt_from_policy_agent",
		ValueType:    common.ValueTypeBoolean,
		ProviderType: "boolean",
	},
	"is_shareable": {
		DisplayName:  "is_shareable",
		ValueType:    common.ValueTypeBoolean,
		ProviderType: "boolean",
	},
	"permitted_spend_types": {
		DisplayName: "permitted_spend_types",
		ValueType:   common.ValueTypeOther,
	},
	"restrictions": {
		DisplayName: "restrictions",
		ValueType:   common.ValueTypeOther,
	},
	"spend_program_id": {
		DisplayName:  "spend_program_id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"state": {
		DisplayName:  "state",
		ValueType:    common.ValueTypeSingleSelect,
		ProviderType: "string",
		Values: staticschema.FieldValues{
			{Value: "ACTIVE", DisplayValue: "ACTIVE"},
			{Value: "ARCHIVED", DisplayValue: "ARCHIVED"},
			{Value: "SUSPENDED", DisplayValue: "SUSPENDED"},
			{Value: "TERMINATED", DisplayValue: "TERMINATED"},
		},
	},
	"suspension": {
		DisplayName: "suspension",
		ValueType:   common.ValueTypeOther,
	},
	"users": {
		DisplayName:  "users",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
}

// vendorCreditFields holds fields for vendors/credits (VendorCreditResource component).
// Manually defined because the Ramp OpenAPI spec uses a doubly-nested array for data.
var vendorCreditFields = staticschema.FieldMetadataMapV2{ // nolint:gochecknoglobals
	"accounting_date": {
		DisplayName:  "Accounting Date",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"accounting_field_selections": {
		DisplayName:  "Accounting Field Selections",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"applied_bills": {
		DisplayName:  "Applied Bills",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"applied_draft_bills": {
		DisplayName:  "Applied Draft Bills",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"archived_at": {
		DisplayName:  "Archived At",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"created_at": {
		DisplayName:  "Created At",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"entity_id": {
		DisplayName:  "Entity Id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"expense_line_items": {
		DisplayName:  "Expense Line Items",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"id": {
		DisplayName:  "Id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"inventory_line_items": {
		DisplayName:  "Inventory Line Items",
		ValueType:    common.ValueTypeOther,
		ProviderType: "array",
	},
	"reference_bill_id": {
		DisplayName:  "Reference Bill Id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"reference_number": {
		DisplayName:  "Reference Number",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"remaining_amount": {
		DisplayName:  "Remaining Amount",
		ValueType:    common.ValueTypeOther,
		ProviderType: "object",
	},
	"sync_status": {
		DisplayName:  "Sync Status",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
	"total_amount": {
		DisplayName:  "Total Amount",
		ValueType:    common.ValueTypeOther,
		ProviderType: "object",
	},
	"total_applied_amount": {
		DisplayName:  "Total Applied Amount",
		ValueType:    common.ValueTypeOther,
		ProviderType: "object",
	},
	"vendor_id": {
		DisplayName:  "Vendor Id",
		ValueType:    common.ValueTypeString,
		ProviderType: "string",
	},
}
