// Package files embeds the Brex OpenAPI specs. See README.md for how to download them.
// Brex publishes one spec per API; only the APIs the connector reads from are kept.
package files

import (
	_ "embed"

	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
)

// nolint:gochecknoglobals
var (
	//go:embed budgets_api.json
	budgetsAPI []byte
	//go:embed expenses_api.json
	expensesAPI []byte
	//go:embed fields_api.json
	fieldsAPI []byte
	//go:embed payments_api.json
	paymentsAPI []byte
	//go:embed team_api.json
	teamAPI []byte
	//go:embed transactions_api.json
	transactionsAPI []byte
	//go:embed travel_api.json
	travelAPI []byte

	OpenApiFiles = []*api.File{
		api.NewFile(budgetsAPI),
		api.NewFile(expensesAPI),
		api.NewFile(fieldsAPI),
		api.NewFile(paymentsAPI),
		api.NewFile(teamAPI),
		api.NewFile(transactionsAPI),
		api.NewFile(travelAPI),
	}

	OutputDir = "providers/brex/internal/metadata"
)
