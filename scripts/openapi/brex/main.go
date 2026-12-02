// Generates providers/brex/metadata/schemas.json from the Brex OpenAPI specs.
//
//	go run ./scripts/openapi/brex
package main

import (
	"log/slog"

	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/internal/staticschema"
	"github.com/amp-labs/connectors/providers/brex/metadata"
	"github.com/amp-labs/connectors/scripts/openapi/brex/internal/files"
	utilsopenapi "github.com/amp-labs/connectors/scripts/openapi/utils"
	"github.com/amp-labs/connectors/tools/fileconv/api3"
	"github.com/amp-labs/connectors/tools/scrapper"
)

// spec pairs one Brex API spec with the list endpoints read from it.
// Each endpoint maps to its object name: the path without the version prefix.
type spec struct {
	file      []byte
	endpoints map[string]string
}

// nolint:gochecknoglobals
var (
	specs = []spec{
		{files.TeamAPI, map[string]string{
			"/v2/users":          "users",
			"/v2/departments":    "departments",
			"/v2/locations":      "locations",
			"/v2/titles":         "titles",
			"/v2/cards":          "cards",
			"/v2/cost_centers":   "cost_centers",
			"/v2/legal_entities": "legal_entities",
		}},
		{files.ExpensesAPI, map[string]string{
			"/v1/expenses":      "expenses",
			"/v1/expenses/card": "expenses/card",
		}},
		{files.TransactionsAPI, map[string]string{
			"/v2/transactions/card/primary": "transactions/card/primary",
			"/v2/accounts/card":             "accounts/card",
			"/v2/accounts/cash":             "accounts/cash",
		}},
		{files.PaymentsAPI, map[string]string{
			"/v1/vendors":         "vendors",
			"/v1/transfers":       "transfers",
			"/v1/linked_accounts": "linked_accounts",
		}},
		// Brex keeps v1 budgets for older integrations; v2 is the current API.
		{files.BudgetsAPI, map[string]string{
			"/v2/budgets":         "budgets",
			"/v2/spend_limits":    "spend_limits",
			"/v1/budget_programs": "budget_programs",
		}},
		{files.TravelAPI, map[string]string{
			"/v1/trips": "trips",
		}},
		{files.FieldsAPI, map[string]string{
			"/v1/fields": "fields",
		}},
	}

	// displayNameOverride names objects whose names hold slashes or underscores.
	displayNameOverride = map[string]string{
		"cost_centers":              "Cost Centers",
		"legal_entities":            "Legal Entities",
		"expenses/card":             "Card Expenses",
		"transactions/card/primary": "Card Transactions",
		"accounts/card":             "Card Accounts",
		"accounts/cash":             "Cash Accounts",
		"linked_accounts":           "Linked Accounts",
		"spend_limits":              "Spend Limits",
		"budget_programs":           "Budget Programs",
	}
)

func main() {
	schemas := staticschema.NewMetadata[staticschema.FieldMetadataMapV2]()
	registry := datautils.NamedLists[string]{}

	for _, apiSpec := range specs {
		explorer, err := api3.NewOpenapiFileManager[any](apiSpec.file).GetExplorer(
			api3.WithDisplayNamePostProcessors(
				api3.CamelCaseToSpaceSeparated,
				api3.CapitalizeFirstLetterEveryWord,
			),
		)
		goutils.MustBeNil(err)

		// Brex list responses hold records under "items". accounts/card returns a top-level array,
		// which the explorer reads without consulting the locator.
		readObjects, err := explorer.ReadObjectsGet(
			api3.NewAllowPathStrategy(datautils.FromMap(apiSpec.endpoints).Keys()),
			apiSpec.endpoints,
			displayNameOverride,
			func(objectName, fieldName string) bool { return fieldName == "items" },
		)
		goutils.MustBeNil(err)

		for _, object := range readObjects {
			if object.Problem != nil {
				slog.Error("schema not extracted", "objectName", object.ObjectName, "error", object.Problem)
			}

			for _, field := range object.Fields {
				schemas.Add("", object.ObjectName, object.DisplayName, object.URLPath, object.ResponseKey,
					utilsopenapi.ConvertMetadataFieldToFieldMetadataMapV2(field), nil, object.Custom)
			}

			for _, queryParam := range object.QueryParams {
				registry.Add(queryParam, object.ObjectName)
			}
		}
	}

	goutils.MustBeNil(metadata.FileManager.SaveSchemas(schemas))
	goutils.MustBeNil(metadata.FileManager.SaveQueryParamStats(scrapper.CalculateQueryParamStats(registry)))

	slog.Info("Completed.")
}
