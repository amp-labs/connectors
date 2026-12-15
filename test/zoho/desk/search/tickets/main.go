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

// Values belong to tickets seeded in the Zoho Desk test org.
// The connection needs the Desk.search.READ scope.
func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetZohoConnector(ctx, providers.ModuleZohoDesk)

	fields := connectors.Fields("id", "ticketNumber", "contactId", "subject", "status")

	// Ticket lookup by ticket number: one match.
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     fields,
		Filter: connectors.SearchFilter{
			FieldFilters: []common.FieldFilter{
				{
					FieldName: "ticketNumber",
					Operator:  common.FilterOperatorEQ,
					Value:     "101",
				},
			},
		},
	})

	// Tickets raised by one contact: three matches, two pages of 2 and 1.
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     fields,
		Filter: connectors.SearchFilter{
			FieldFilters: []common.FieldFilter{
				{
					FieldName: "contactId",
					Operator:  common.FilterOperatorEQ,
					Value:     "1473556000000440001",
				},
			},
		},
		Limit: 2,
	})
}
