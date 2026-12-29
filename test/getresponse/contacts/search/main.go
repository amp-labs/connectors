package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/getresponse"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Values for a contact that exists in the connected GetResponse account.
// Copy contactId / email / campaignId from: go run ./test/getresponse/contacts/read/main.go
const (
	contactID        = "pV3r"
	contactEmail     = "john.doe@example.com"
	campaignID       = "C" // list/campaign the contact belongs to
	searchPageSize   = 10
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetGetResponseConnector(ctx)

	fields := connectors.Fields("contactId", "email", "name", "createdOn")

	slog.Info("Searching contact by contactId...")
	testscenario.SearchThroughPages(ctx, conn, common.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter:     equals("contactId", contactID),
	})

	slog.Info("Searching contact by id alias...")
	testscenario.SearchThroughPages(ctx, conn, common.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter:     equals("id", contactID),
	})

	slog.Info("Searching contact by email (exactMatch)...")
	testscenario.SearchThroughPages(ctx, conn, common.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter:     equals("email", contactEmail),
	})

	slog.Info("Searching contacts by campaignId (list)...")
	testscenario.SearchThroughPages(ctx, conn, common.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter:     equals("campaignId", campaignID),
		Limit:      searchPageSize,
	})

	slog.Info("Contact search live test completed")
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