package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/brex"
	"github.com/amp-labs/connectors/test/utils"
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetBrexConnector(ctx)

	name := fmt.Sprintf("Connector test %d", time.Now().Unix())

	slog.Info("Creating department", "name", name)

	created, err := conn.Write(ctx, common.WriteParams{
		ObjectName: "departments",
		RecordData: map[string]any{
			"name":        name,
			"description": "Created by the Ampersand connector test script",
		},
	})
	if err != nil {
		utils.Fail("error creating department", "error", err)
	}

	utils.DumpJSON(created, os.Stdout)

	slog.Info("Updating department", "id", created.RecordId)

	updated, err := conn.Write(ctx, common.WriteParams{
		ObjectName: "departments",
		RecordId:   created.RecordId,
		RecordData: map[string]any{"name": name + " (renamed)"},
	})
	if err != nil {
		utils.Fail("error updating department", "error", err)
	}

	utils.DumpJSON(updated, os.Stdout)
}
