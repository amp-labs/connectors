package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/brex"
	"github.com/amp-labs/connectors/test/utils"
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetBrexConnector(ctx)

	since := time.Now().Add(-30 * 24 * time.Hour)

	reads := []common.ReadParams{
		{ObjectName: "users", Fields: connectors.Fields("id", "email", "first_name", "last_name", "status")},
		{ObjectName: "departments", Fields: connectors.Fields("id", "name")},
		{ObjectName: "cards", Fields: connectors.Fields("id", "card_name", "status", "owner")},
		{ObjectName: "accounts/card", Fields: connectors.Fields("id", "status", "current_balance")},
		{ObjectName: "expenses/card", Fields: connectors.Fields("id", "memo", "status", "updated_at"), Since: since},
		{ObjectName: "transactions/card/primary", Fields: connectors.Fields("id", "amount", "posted_at_date"), Since: since},
	}

	for _, params := range reads {
		slog.Info("Reading " + params.ObjectName)

		res, err := conn.Read(ctx, params)
		if err != nil {
			utils.Fail("error reading "+params.ObjectName, "error", err)
		}

		utils.DumpJSON(res, os.Stdout)
	}
}
