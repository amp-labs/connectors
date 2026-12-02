package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/bamboohr"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetBambooHRConnector(ctx)

	tests := []common.ReadParams{
		{
			ObjectName: "employees",
			Fields:     connectors.Fields("employeeId", "firstName", "lastName", "status"),
			PageSize:   100,
		},
		{
			ObjectName: "time-off/requests",
			Fields:     connectors.Fields("id", "employeeId", "status"),
			PageSize:   50,
		},
		{
			ObjectName: "time-tracking/projects",
			Fields:     connectors.Fields("id", "name"),
		},
	}

	for _, params := range tests {
		if !testscenario.CheckRead(ctx, conn, params) {
			slog.Error("Read failed", "object", params.ObjectName)

			return
		}
	}
}