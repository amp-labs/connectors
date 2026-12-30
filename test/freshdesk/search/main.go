package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/freshdesk"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Values of a contact and a ticket that exist in the test account.
// The contact ("Search Test Contact") is the requester of 3 tickets, the ticket below is one of them.
const (
	contactID     = "39006759102"
	contactEmail  = "search.test.contact@example.com"
	contactPhone  = "+15555550123"
	contactMobile = "+15555550199"
	ticketID      = "4"
)

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetFreshdeskConnector(ctx)

	contactFields := connectors.Fields("id", "name", "email", "phone", "mobile")
	ticketFields := connectors.Fields("id", "subject", "status", "requester_id")

	slog.Info("Searching contact by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("id", contactID),
	})

	slog.Info("Searching contact by email...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("email", contactEmail),
	})

	slog.Info("Searching contact by phone...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("phone", contactPhone),
	})

	slog.Info("Searching contact by mobile...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("mobile", contactMobile),
	})

	slog.Info("Searching ticket by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     ticketFields,
		Filter:     equals("id", ticketID),
	})

	slog.Info("Searching tickets by requester id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     ticketFields,
		Filter:     equals("requester_id", contactID),
		Limit:      1,
	})

	// Identifiers can also be given as numbers, as they come in Freshdesk responses.
	slog.Info("Searching ticket by id given as an integer...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     ticketFields,
		Filter:     equals("id", 4),
	})

	slog.Info("Searching tickets by requester id given as a JSON number...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     ticketFields,
		Filter:     equals("requester_id", float64(39006759102)),
	})
}

func equals(fieldName string, value any) connectors.SearchFilter {
	return connectors.SearchFilter{
		FieldFilters: []common.FieldFilter{
			{
				FieldName: fieldName,
				Operator:  common.FilterOperatorEQ,
				Value:     value,
			},
		},
	}
}
