package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	connTest "github.com/amp-labs/connectors/test/dropbox"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Values for a file that exists in the connected Dropbox account.
// Copy id / path / name from: go run ./test/dropbox/files/read/main.go
const (
	fileID          = "id:CC4V1knmiGUAAAAAAAAABg"
	filePathDisplay = "/DROPBOX_READ_PR_DESCRIPTION.md"
	searchFileName  = "DROPBOX_READ_PR_DESCRIPTION.md"
	searchFolder    = "" // parent folder for name search; "" = account root
)

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetDropboxConnector(ctx)

	slog.Info("Searching file by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "files",
		Fields:     connectors.Fields("id", "name", "path_display"),
		Filter:     equals("id", fileID),
	})

	slog.Info("Searching file by path_display...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "files",
		Fields:     connectors.Fields("id", "name", "path_display"),
		Filter:     equals("path_display", filePathDisplay),
	})

	slog.Info("Searching files by name in folder...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "files",
		Fields:     connectors.Fields("id", "name", "path_display"),
		Filter: equals("name", searchFileName).
			FilterBy("path", common.FilterOperatorEQ, searchFolder),
	})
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
