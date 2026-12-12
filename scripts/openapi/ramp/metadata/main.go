// Extracts list endpoint schemas from the Ramp OpenAPI spec and writes
// providers/ramp/internal/metadata/objectsMetadata.json.gz.
package main

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/filters"
	mapping "github.com/amp-labs/connectors/scripts/openapi/internal/api/map"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/output"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/pipeline"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
	"github.com/amp-labs/connectors/scripts/openapi/internal/core"
	"github.com/amp-labs/connectors/scripts/openapi/ramp/internal/files"
	"github.com/getkin/kin-openapi/openapi3"
)

const apiPrefix = "/developer/v1/"

// readObjects lists the Ramp collection endpoints exposed by the connector.
//
// cards and limits are no longer in Ramp's published spec. They are kept in manual-objects.json
// with their last published fields so that existing integrations keep working.
//
//nolint:gochecknoglobals
var readObjects = filters.NewRules(
	"/developer/v1/accounting/accounts",
	"/developer/v1/accounting/fields",
	"/developer/v1/accounting/tax/rates",
	"/developer/v1/accounting/vendors",
	"/developer/v1/audit-logs/events",
	"/developer/v1/bank-accounts",
	"/developer/v1/banking/accounts",
	"/developer/v1/billing/statements",
	"/developer/v1/bills",
	"/developer/v1/bills/drafts",
	"/developer/v1/cards/physical",
	"/developer/v1/cards/virtual",
	"/developer/v1/cashbacks",
	"/developer/v1/departments",
	"/developer/v1/entities",
	"/developer/v1/funds",
	"/developer/v1/item-receipts",
	"/developer/v1/locations",
	"/developer/v1/memos",
	"/developer/v1/merchants",
	"/developer/v1/payments",
	"/developer/v1/purchase-orders",
	"/developer/v1/receipts",
	"/developer/v1/reimbursements",
	"/developer/v1/repayments",
	"/developer/v1/spend-programs",
	"/developer/v1/statements",
	"/developer/v1/transactions",
	"/developer/v1/transfers",
	"/developer/v1/trips",
	"/developer/v1/unified-requests",
	"/developer/v1/users",
	"/developer/v1/vendors",
	"/developer/v1/vendors/credits",
)

//nolint:gochecknoglobals
var displayNameOverride = core.NewTrackedMap(map[string]string{
	"/developer/v1/audit-logs/events": "Audit Logs",
	"/developer/v1/bills/drafts":      "Bill Drafts",
	"/developer/v1/cards/physical":    "Physical Cards",
	"/developer/v1/cards/virtual":     "Virtual Cards",
	"/developer/v1/vendors/credits":   "Vendor Credits",
})

func main() {
	doc, err := openapi3.NewLoader().LoadFromData(files.SpecFile)
	goutils.MustBeNil(err)

	unwrapNestedDataArrays(doc)

	getSchemas, err := api.NewExtractor(doc).ExtractListSchemas(api.GET,
		// Paginated list responses keep records under "data".
		// unified-requests responds with a top-level array, which needs no locator.
		api.List.WithArrayLocator(api.ArrayLocationAtData),
	)
	goutils.MustBeNil(err)

	pipe := pipeline.NewSchemaPipe(getSchemas).
		Filter(filters.KeepWithPath(filters.AndPathMatcher{
			filters.NoIdPath{}, filters.NewAllowPathStrategy(readObjects),
		})).
		Map(objectNameWithoutAPIPrefix).
		Map(mapping.DisplayNameFromObjectName).
		Map(mapping.DisplayNameFormat(
			hyphensAndSlashesToSpaces,
			mapping.CapitalizeFirstLetterEveryWord,
		)).
		Map(mapping.DisplayNameOverride(displayNameOverride))

	output.PrintUnusedRules("readObjects", readObjects)
	output.PrintRedundantKeys("displayNameOverride", displayNameOverride)

	goutils.MustBeNil(output.WriteZippedMetadata(files.OutputDir, pipe,
		output.WithManualObjects(files.ManualObjects)))
	goutils.MustBeNil(output.WriteQueryParamStats(files.OutputDir, pipe))
	goutils.MustBeNil(output.WriteEndpoints(files.OutputDir, &pipe, nil, nil, nil))
}

// unwrapNestedDataArrays fixes list responses whose "data" property is declared as an array of arrays.
//
// Ramp's spec declares trips and vendors/credits as
//
//	"data": {"type": "array", "items": {"type": "array", "items": {"$ref": "#/components/schemas/TripResource"}}}
//
// while the endpoints return a flat list of records under "data", like every other paginated endpoint.
// Removing the extra array level lets the extractor read fields from the record schema.
func unwrapNestedDataArrays(doc *openapi3.T) {
	for path, item := range doc.Paths.Map() {
		data := listDataProperty(item)
		if data == nil || data.Items == nil || data.Items.Value == nil {
			continue
		}

		nested := data.Items.Value
		if nested.Type == nil || !nested.Type.Is(openapi3.TypeArray) || nested.Items == nil {
			continue
		}

		slog.Info("unwrapping nested data array", "path", path)

		data.Items = nested.Items
	}
}

// listDataProperty returns the schema of the "data" property in a GET 200 JSON response, if any.
func listDataProperty(item *openapi3.PathItem) *openapi3.Schema {
	if item.Get == nil {
		return nil
	}

	response := item.Get.Responses.Status(http.StatusOK)
	if response == nil || response.Value == nil {
		return nil
	}

	media := response.Value.Content.Get("application/json")
	if media == nil || media.Schema == nil || media.Schema.Value == nil {
		return nil
	}

	data := media.Schema.Value.Properties["data"]
	if data == nil {
		return nil
	}

	return data.Value
}

// objectNameWithoutAPIPrefix names objects by their path after /developer/v1/, e.g. "bills/drafts".
// The URL path keeps the prefix, so the connector can append it to the provider base URL.
func objectNameWithoutAPIPrefix(schema spec.Schema) spec.Schema {
	schema.ObjectName = strings.TrimPrefix(schema.UrlPath, apiPrefix)

	return schema
}

func hyphensAndSlashesToSpaces(name string) string {
	return strings.NewReplacer("-", " ", "/", " ").Replace(name)
}
