// Package files embeds the Brex OpenAPI specs, downloaded from https://developer.brex.com/.
// Brex publishes one spec per API; only the APIs the connector reads from are kept.
package files

import (
	_ "embed"
)

// nolint:gochecknoglobals
var (
	//go:embed budgets_api.json
	BudgetsAPI []byte
	//go:embed expenses_api.json
	ExpensesAPI []byte
	//go:embed fields_api.json
	FieldsAPI []byte
	//go:embed payments_api.json
	PaymentsAPI []byte
	//go:embed team_api.json
	TeamAPI []byte
	//go:embed transactions_api.json
	TransactionsAPI []byte
	//go:embed travel_api.json
	TravelAPI []byte
)
