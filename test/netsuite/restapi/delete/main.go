package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/netsuite"
	"github.com/amp-labs/connectors/test/utils"
)

const TimeoutSeconds = 60

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetNetsuiteRESTAPIConnector(ctx)

	ctx, done = context.WithTimeout(ctx, TimeoutSeconds*time.Second)
	defer done()

	slog.Info("Creating customer to delete..")

	writeRes, err := conn.Write(ctx, common.WriteParams{
		ObjectName: "customer",
		RecordData: map[string]any{
			"companyName": "Delete Test " + time.Now().Format("20060102-150405"),
			"subsidiary":  "1",
		},
	})
	if err != nil {
		utils.Fail("error creating customer", "error", err)
	}

	slog.Info("Customer created", "recordId", writeRes.RecordId)

	params := common.DeleteParams{ObjectName: "customer", RecordId: writeRes.RecordId}

	deleteRes, err := conn.Delete(ctx, params)
	if err != nil {
		utils.Fail("error deleting customer", "error", err)
	}

	utils.DumpJSON(deleteRes, os.Stdout)

	// The record must be gone: deleting it again should fail with a not-found error from NetSuite.
	if _, err := conn.Delete(ctx, params); err == nil {
		utils.Fail("second delete succeeded, record was not actually deleted", "recordId", writeRes.RecordId)
	} else {
		slog.Info("Second delete failed as expected", "error", err)
	}

	slog.Info("Delete test completed successfully")
}
