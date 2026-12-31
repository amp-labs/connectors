package testscenario

import (
	"context"
	"log/slog"
	"os"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils"
)

// ReadThroughPages reads records from a connector page by page until the
// connector reports no more pages. It is primarily useful in tests for
// verifying that pagination terminates and does not loop indefinitely.
func ReadThroughPages(ctx context.Context, connector connectors.ReadConnector, params common.ReadParams) {
	readThroughPages(ctx, connector, params, func(result *common.ReadResult) {
		utils.DumpJSON(result, os.Stdout)
	})
}

// ReadThroughPagesFieldsOnly reads records from a connector page by page until
// the connector reports no more pages. It is primarily useful in tests for
// verifying that pagination terminates and for printing only the parsed fields
// without the raw payload.
func ReadThroughPagesFieldsOnly(ctx context.Context, connector connectors.ReadConnector, params common.ReadParams) {
	readThroughPages(ctx, connector, params, func(result *common.ReadResult) {
		utils.PrintReadResultWithoutRaw(result, os.Stdout)
	})
}

func readThroughPages(ctx context.Context, connector connectors.ReadConnector, params common.ReadParams,
	printer func(result *common.ReadResult),
) {
	var (
		read = &common.ReadResult{
			Done: false, // seed initial state so the loop runs at least once
		}
		err error
	)

	numPages := 0
	totalNumRecords := int64(0)

	for !read.Done {
		// Advance pagination.
		params.NextPage = read.NextPage

		read, err = connector.Read(ctx, params)
		if err != nil {
			utils.Fail("error reading from connector", "error", err)
		}

		// Log and dump results for inspection.
		slog.Info("Reading...", "page", params.NextPage)
		printer(read)
		totalNumRecords += read.Rows

		numPages += 1
	}

	slog.Info("Paginated read is completed",
		"numPages", numPages,
		"totalNumRecords", totalNumRecords,
	)
}

// SearchThroughPages searches records from a connector page by page.
// It continues advancing pagination until no more pages remain.
// This is useful in tests to ensure pagination terminates and does not loop infinitely.
func SearchThroughPages(ctx context.Context, connector connectors.SearchConnector, params common.SearchParams) {
	var (
		read = &common.SearchResult{
			Done: false, // seed initial state so the loop runs at least once
		}
		err error
	)

	numPages := 0

	for !read.Done {
		// Advance pagination.
		params.NextPage = read.NextPage

		read, err = connector.Search(ctx, &params)
		if err != nil {
			utils.Fail("error reading from connector", "error", err)
		}

		// Log and dump results for inspection.
		slog.Info("Reading...", "page", params.NextPage)
		utils.DumpJSON(read, os.Stdout)

		numPages += 1
	}

	slog.Info("Number of pages read", "numPages", numPages)
}
