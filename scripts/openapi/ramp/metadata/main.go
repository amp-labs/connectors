// Extracts list endpoint schemas from the Ramp OpenAPI spec and writes
// providers/ramp/internal/metadata/objectsMetadata.json.gz.
package main

import (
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
)

const apiPrefix = "/developer/v1/"

// readObjects lists the Ramp collection endpoints exposed by the connector.
//
// audit-logs/events and trips are not listed: their responses declare "data" as an array of arrays,
// so their fields are defined in manual-objects.json.
//
//nolint:gochecknoglobals
var readObjects = filters.NewRules(
	"/developer/v1/accounting/accounts",
	"/developer/v1/accounting/fields",
	"/developer/v1/accounting/vendors",
	"/developer/v1/bank-accounts",
	"/developer/v1/bills",
	"/developer/v1/bills/drafts",
	"/developer/v1/cards",
	"/developer/v1/cashbacks",
	"/developer/v1/departments",
	"/developer/v1/entities",
	"/developer/v1/item-receipts",
	"/developer/v1/limits",
	"/developer/v1/locations",
	"/developer/v1/memos",
	"/developer/v1/merchants",
	"/developer/v1/purchase-orders",
	"/developer/v1/receipts",
	"/developer/v1/reimbursements",
	"/developer/v1/repayments",
	"/developer/v1/spend-programs",
	"/developer/v1/statements",
	"/developer/v1/transactions",
	"/developer/v1/transfers",
	"/developer/v1/unified-requests",
	"/developer/v1/users",
	"/developer/v1/vendors",
)

//nolint:gochecknoglobals
var displayNameOverride = core.NewTrackedMap(map[string]string{
	"/developer/v1/bills/drafts": "Bill Drafts",
})

func main() {
	extractor, err := files.OpenApiFile.Extractor()
	goutils.MustBeNil(err)

	getSchemas, err := extractor.ExtractListSchemas(api.GET,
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

// objectNameWithoutAPIPrefix names objects by their path after /developer/v1/, e.g. "bills/drafts".
// The URL path keeps the prefix, so the connector can append it to the provider base URL.
func objectNameWithoutAPIPrefix(schema spec.Schema) spec.Schema {
	schema.ObjectName = strings.TrimPrefix(schema.UrlPath, apiPrefix)

	return schema
}

func hyphensAndSlashesToSpaces(name string) string {
	return strings.NewReplacer("-", " ", "/", " ").Replace(name)
}
