package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/getresponse"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Use an email that belongs to a single contact in the connected account.
const (
	contactEmail   = "lhernandez@example.com"
	searchPageSize = 10
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetGetResponseConnector(ctx)

	fields := connectors.Fields("contactId", "email", "name", "createdOn", "campaign")

	slog.Info("Searching contact by email (exactMatch)...")
	result, err := conn.Search(ctx, &common.SearchParams{
		ObjectName: "contacts",
		Fields:     fields,
		Filter:     equals("email", contactEmail),
	})
	if err != nil {
		utils.Fail("error searching by email", "error", err)
	}
	utils.DumpJSON(result, os.Stdout)
	if len(result.Data) != 1 || !result.Done {
		utils.Fail("choose an email matching exactly one contact", "rows", result.Rows)
	}

	contact := result.Data[0].Raw
	contactID, _ := contact["contactId"].(string)
	campaign, _ := contact["campaign"].(map[string]any)
	campaignID, _ := campaign["campaignId"].(string)
	if contactID == "" || campaignID == "" {
		utils.Fail("email result missing contactId or campaign.campaignId")
	}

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
