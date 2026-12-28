// Extracts list endpoint schemas from the Brex OpenAPI specs and writes
// providers/brex/internal/metadata/objectsMetadata.json.gz.
//
//	go run ./scripts/openapi/brex/metadata
package main

import (
	"strings"

	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/scripts/openapi/brex/internal/files"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/filters"
	mapping "github.com/amp-labs/connectors/scripts/openapi/internal/api/map"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/merging"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/output"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/pipeline"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
	"github.com/amp-labs/connectors/scripts/openapi/internal/core"
)

// nolint:gochecknoglobals
var (
	// readObjects lists the Brex collection endpoints exposed by the connector.
	readObjects = filters.NewRules(
		// Team API.
		"/v2/users",
		"/v2/departments",
		"/v2/locations",
		"/v2/titles",
		"/v2/cards",
		"/v2/cost_centers",
		"/v2/legal_entities",
		// Expenses API.
		"/v1/expenses",
		"/v1/expenses/card",
		// Transactions API.
		"/v2/transactions/card/primary",
		"/v2/accounts/card",
		"/v2/accounts/cash",
		// Payments API.
		"/v1/vendors",
		"/v1/transfers",
		"/v1/linked_accounts",
		// Budgets API. Brex keeps v1 budgets for older integrations; v2 is the current API.
		"/v2/budgets",
		"/v2/spend_limits",
		"/v1/budget_programs",
		// Travel API.
		"/v1/trips",
		// Fields API.
		"/v1/fields",
	)

	displayNameOverride = core.NewTrackedMap(map[string]string{
		"/v1/expenses/card":             "Card Expenses",
		"/v2/transactions/card/primary": "Card Transactions",
		"/v2/accounts/card":             "Card Accounts",
		"/v2/accounts/cash":             "Cash Accounts",
	})
)

func main() {
	pipe := pipeline.NewSchemaPipe(nil)

	for _, file := range files.OpenApiFiles {
		pipe = pipeline.Combine(pipe, objects(file), merging.CombineByObjectName, merging.ChooseLeft)
	}

	output.PrintUnusedRules("readObjects", readObjects)
	output.PrintRedundantKeys("displayNameOverride", displayNameOverride)

	goutils.MustBeNil(output.WriteZippedMetadata(files.OutputDir, pipe))
	goutils.MustBeNil(output.WriteQueryParamStats(files.OutputDir, pipe))
	goutils.MustBeNil(output.WriteEndpoints(files.OutputDir, &pipe, nil, nil, nil))
}

func objects(file *api.File) pipeline.Pipeline[spec.Schema] {
	extractor, err := file.Extractor()
	goutils.MustBeNil(err)

	getSchemas, err := extractor.ExtractListSchemas(api.GET,
		// Brex list responses hold records under "items".
		// accounts/card responds with a top-level array, which needs no locator.
		api.List.WithArrayLocator(func(objectName, fieldName string) bool {
			return fieldName == "items"
		}),
	)
	goutils.MustBeNil(err)

	return pipeline.NewSchemaPipe(getSchemas).
		Filter(filters.KeepWithPath(filters.NewAllowPathStrategy(readObjects))).
		Map(objectNameWithoutVersion).
		Map(mapping.DisplayNameFromObjectName).
		Map(mapping.DisplayNameFormat(
			mapping.CamelCaseToSpaceSeparated,
			mapping.CapitalizeFirstLetterEveryWord,
		)).
		Map(mapping.DisplayNameOverride(displayNameOverride))
}

// objectNameWithoutVersion names objects by their path after the version, e.g. "expenses/card".
// The URL path keeps the version, because Brex versions each endpoint separately.
func objectNameWithoutVersion(schema spec.Schema) spec.Schema {
	_, schema.ObjectName, _ = strings.Cut(strings.TrimPrefix(schema.UrlPath, "/"), "/")

	return schema
}
