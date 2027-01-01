package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/dynamicscrm"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Objects read incrementally, with fields to show.
// In the test environment, one account, contact, lead and opportunity were created after since.
// The rest are older sample data. A few system users were modified after since as well.
var objects = map[string][]string{ // nolint:gochecknoglobals
	"accounts":      {"accountid", "name", "modifiedon"},
	"contacts":      {"contactid", "fullname", "modifiedon"},
	"leads":         {"leadid", "subject", "modifiedon"},
	"opportunities": {"opportunityid", "name", "modifiedon"},
	"systemusers":   {"systemuserid", "fullname", "modifiedon"},
}

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetMSDynamics365CRMConnector(ctx)

	since := time.Date(2026, time.December, 16, 0, 0, 0, 0, time.UTC)

	for objectName, fields := range objects {
		slog.Info("Reading records modified since", "object", objectName, "since", since)
		testscenario.ReadThroughPages(ctx, conn, common.ReadParams{
			ObjectName: objectName,
			Fields:     connectors.Fields(fields...),
			Since:      since,
		})
	}

	slog.Info("Reading system users modified within a window", "since", since.AddDate(0, 0, -1), "until", since)
	testscenario.ReadThroughPages(ctx, conn, common.ReadParams{
		ObjectName: "systemusers",
		Fields:     connectors.Fields(objects["systemusers"]...),
		Since:      since.AddDate(0, 0, -1),
		Until:      since,
	})
}
