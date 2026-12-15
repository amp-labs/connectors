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
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetDropboxConnector(ctx)

	searchByID(ctx, conn)
	searchByName(ctx, conn)
}

func searchByID(ctx context.Context, conn connectors.SearchConnector) {
	slog.Info("=== Search files by id ===")

	res, err := conn.Search(ctx, &common.SearchParams{
		ObjectName: "files",
		Fields:     connectors.Fields("id", "name", "path_display"),
		Filter: common.SearchFilter{}.FilterBy("id", common.FilterOperatorEQ, "id:REPLACE_ME"),
	})
	if err != nil {
		utils.Fail("search by id failed", "error", err)
	}

	slog.Info("search result", "rows", res.Rows, "done", res.Done)
}

func searchByName(ctx context.Context, conn connectors.SearchConnector) {
	slog.Info("=== Search files by name in folder ===")

	res, err := conn.Search(ctx, &common.SearchParams{
		ObjectName: "files",
		Fields:     connectors.Fields("id", "name", "path_display"),
		Filter: common.SearchFilter{}.
			FilterBy("name", common.FilterOperatorEQ, "notes.txt").
			FilterBy("path", common.FilterOperatorEQ, ""),
	})
	if err != nil {
		utils.Fail("search by name failed", "error", err)
	}

	slog.Info("search result", "rows", res.Rows, "done", res.Done, "next", res.NextPage)
}