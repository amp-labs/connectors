package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
	connTest "github.com/amp-labs/connectors/test/zoho"
)

// Values belong to contacts seeded in the Zoho Desk test org.
// The connection needs the Desk.search.READ scope.
func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetZohoConnector(ctx, providers.ModuleZohoDesk)

	fields := connectors.Fields("id", "firstName", "lastName", "email", "phone", "mobile")

	// Contact lookups by id, email, phone and mobile: one match each.
	for _, filter := range []common.FieldFilter{
		{FieldName: "id", Operator: common.FilterOperatorEQ, Value: "1473556000000440001"},
		{FieldName: "email", Operator: common.FilterOperatorEQ, Value: "pager1.225995@alpha.example.com"},
		{FieldName: "phone", Operator: common.FilterOperatorEQ, Value: "+1 415 551 5995"},
		{FieldName: "mobile", Operator: common.FilterOperatorEQ, Value: "+1 650 777 5995"},
	} {
		testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
			ObjectName: "contacts",
			Fields:     fields,
			Filter:     connectors.SearchFilter{FieldFilters: []common.FieldFilter{filter}},
		})
	}

	// 104 contacts share this last name: three pages of 50, 50 and 4.
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter: connectors.SearchFilter{
			FieldFilters: []common.FieldFilter{
				{
					FieldName: "lastName",
					Operator:  common.FilterOperatorEQ,
					Value:     "Probe225995",
				},
			},
		},
		Limit: 50,
	})
}
