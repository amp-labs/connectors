package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
	connTest "github.com/amp-labs/connectors/test/zendesksupport"
)

// Values of a user and a ticket that exist in the test account.
// The user ("Search Test User") is the requester of 3 tickets, the ticket below is one of them.
// The phone is stored as `+15555550123`, the formatted form is used to show it still matches.
const (
	userID    = "53804279839761"
	userEmail = "search.test.user@example.com"
	userPhone = "+1 (555) 555-0123"
	ticketID  = "2"
)

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetZendeskSupportConnector(ctx)

	slog.Info("Searching user by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "users",
		Fields:     connectors.Fields("id", "name", "email", "phone"),
		Filter:     equals("id", userID),
	})

	slog.Info("Searching user by email...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "users",
		Fields:     connectors.Fields("id", "name", "email", "phone"),
		Filter:     equals("email", userEmail),
	})

	slog.Info("Searching user by phone...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "users",
		Fields:     connectors.Fields("id", "name", "email", "phone"),
		Filter:     equals("phone", userPhone),
	})

	slog.Info("Searching ticket by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     connectors.Fields("id", "subject", "status", "requester_id"),
		Filter:     equals("id", ticketID),
	})

	slog.Info("Searching tickets by requester id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "tickets",
		Fields:     connectors.Fields("id", "subject", "status", "requester_id"),
		Filter:     equals("requester_id", userID),
		Limit:      1,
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
