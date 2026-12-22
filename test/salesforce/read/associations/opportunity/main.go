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

	// Test Opportunity associations
	fmt.Println("\nTesting Opportunity associations (Opportunity -> Account, Contacts)...")

	testscenario.ReadThroughPages(ctx, conn, connectors.ReadParams{
		ObjectName: "Opportunity",
		Fields:     connectors.Fields("AMPERSAND-all"),
		//Fields: connectors.Fields("Id", "Name", "Amount", "StageName", "CloseDate"),

		// Test both parent relationship (accounts) and junction relationship (contacts)
		AssociatedObjects: []string{"accounts", "contacts"},
	})
}
