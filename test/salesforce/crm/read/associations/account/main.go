package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors"
	connTest "github.com/amp-labs/connectors/test/salesforce"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

const TimeoutSeconds = 30

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetSalesforceConnector(ctx)

	ctx, done = context.WithTimeout(ctx, TimeoutSeconds*time.Second)
	defer done()

	// Test Account associations
	fmt.Println("Testing Account associations (Account -> Contacts, Opportunities)...")

	testscenario.ReadThroughPages(ctx, conn, connectors.ReadParams{
		ObjectName: "Account",
		Fields:     connectors.Fields("Id", "Name", "BillingCity", "IsDeleted", "SystemModstamp"),
		Since:      timestamp("2024-08-28T13:47:37"),

		// Names must be plural, i.e. "Contacts", "Opportunities", etc.
		AssociatedObjects: []string{"Contacts", "Opportunities"},
	})
}

func timestamp(text string) time.Time {
	return utils.TimestampFormat("2006-01-02T15:04:05", text)
}
