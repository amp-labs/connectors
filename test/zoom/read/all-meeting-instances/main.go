package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
	connTest "github.com/amp-labs/connectors/test/zoom"
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()
	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetZoomConnector(ctx)

	testscenario.ReadThroughPages(ctx, conn, common.ReadParams{
		ObjectName: "AMPERSAND-all_meeting_instances",
		Fields:     connectors.Fields("email"),
		// Setting Since causes the from and to query parameters to use the same date: today's date.
		// For example: from=2026-12-03&to=2026-12-03
		Since: time.Now(),
		AssociatedObjects: []string{
			"participants",
			"transcript",
			"summary",
		},
	})
}
