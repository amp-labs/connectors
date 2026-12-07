package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	cb "github.com/amp-labs/connectors/providers/chargebee"
	"github.com/amp-labs/connectors/test/chargebee"
	"github.com/amp-labs/connectors/test/utils"
)

// Reads the first customer, invoice and subscription, then searches for each
// by the fields the ticket asks for, so every search should return that record.
func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := chargebee.GetChargebeeConnector(ctx)

	customer := first(ctx, conn, "customers")
	search(ctx, conn, "customers", "id", customer["id"])
	search(ctx, conn, "customers", "email", customer["email"])
	search(ctx, conn, "customers", "phone", customer["phone"])

	for _, object := range []string{"invoices", "subscriptions"} {
		record := first(ctx, conn, object)
		search(ctx, conn, object, "id", record["id"])
		search(ctx, conn, object, "customer_id", record["customer_id"])
		search(ctx, conn, object, "status", record["status"])
	}
}

func first(ctx context.Context, conn *cb.Connector, object string) map[string]any {
	res, err := conn.Read(ctx, common.ReadParams{ObjectName: object, Fields: connectors.Fields("id")})
	if err != nil || len(res.Data) == 0 {
		utils.Fail("no record to search for", "object", object, "error", err)
	}

	return res.Data[0].Raw
}

func search(ctx context.Context, conn *cb.Connector, object, field string, value any) {
	if value == nil {
		slog.Warn("skipping search, record has no value", "object", object, "field", field)

		return
	}

	res, err := conn.Search(ctx, &common.SearchParams{
		ObjectName: object,
		Fields:     connectors.Fields("id", field),
		Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
			FieldName: field, Operator: common.FilterOperatorEQ, Value: value,
		}}},
		Limit: 5,
	})
	if err != nil {
		utils.Fail("error searching Chargebee", "object", object, "field", field, "error", err)
	}

	slog.Info("search", "object", object, "filter", fmt.Sprintf("%s eq %v", field, value),
		"rows", res.Rows, "done", res.Done, "nextPage", res.NextPage)

	if res.Rows == 0 {
		utils.Fail("expected at least one match", "object", object, "field", field)
	}

	utils.DumpJSON(res.Data[0].Fields, os.Stdout)
}
