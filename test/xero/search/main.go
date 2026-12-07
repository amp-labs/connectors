package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/xero"
	"github.com/amp-labs/connectors/test/utils"
	connTest "github.com/amp-labs/connectors/test/xero"
	"github.com/brianvoe/gofakeit/v6"
)

// Creates a contact and a draft invoice for it, then searches for each by the
// fields the connector supports, so every search should return at least that record.
func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetXeroConnector(ctx)

	if _, err := conn.GetPostAuthInfo(ctx); err != nil {
		utils.Fail(err.Error())
	}

	contact := create(ctx, conn, "contacts", map[string]any{
		"Name":         "Search Test " + gofakeit.UUID(),
		"EmailAddress": gofakeit.Email(),
	})

	invoice := create(ctx, conn, "invoices", map[string]any{
		"Type":    "ACCREC",
		"Status":  "DRAFT",
		"Contact": map[string]any{"ContactID": contact["ContactID"]},
		"LineItems": []any{map[string]any{
			"Description": "Search test", "Quantity": 1, "UnitAmount": 10,
		}},
	})

	invoiceContact, _ := invoice["Contact"].(map[string]any)

	search(ctx, conn, "contacts", "ContactID", contact["ContactID"])
	search(ctx, conn, "contacts", "EmailAddress", contact["EmailAddress"])
	search(ctx, conn, "contacts", "Name", contact["Name"])
	search(ctx, conn, "invoices", "InvoiceID", invoice["InvoiceID"])
	search(ctx, conn, "invoices", "InvoiceNumber", invoice["InvoiceNumber"])
	search(ctx, conn, "invoices", "Contact.ContactID", invoiceContact["ContactID"])
	search(ctx, conn, "invoices", "Status", invoice["Status"])
	search(ctx, conn, "invoices", "Type", invoice["Type"])
}

// create writes one record and returns it as Xero echoes it back under the object's plural key.
func create(ctx context.Context, conn *xero.Connector, object string, record map[string]any) map[string]any {
	res, err := conn.Write(ctx, common.WriteParams{ObjectName: object, RecordData: record})
	if err != nil {
		utils.Fail("error creating Xero record", "object", object, "error", err)
	}

	key := strings.ToUpper(object[:1]) + object[1:]

	records, _ := res.Data[key].([]any)
	if len(records) == 0 {
		utils.Fail("created record missing from response", "object", object)
	}

	created, _ := records[0].(map[string]any)

	return created
}

func search(ctx context.Context, conn *xero.Connector, object, field string, value any) {
	res, err := conn.Search(ctx, &common.SearchParams{
		ObjectName: object,
		Fields:     connectors.Fields(field),
		Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
			FieldName: field, Operator: common.FilterOperatorEQ, Value: value,
		}}},
		Limit: 5,
	})
	if err != nil {
		utils.Fail("error searching Xero", "object", object, "field", field, "error", err)
	}

	slog.Info("search", "object", object, "filter", fmt.Sprintf("%s eq %v", field, value),
		"rows", res.Rows, "done", res.Done, "nextPage", res.NextPage)

	if res.Rows == 0 {
		utils.Fail("expected at least one match", "object", object, "field", field)
	}

	utils.DumpJSON(res.Data[0].Fields, os.Stdout)
}
