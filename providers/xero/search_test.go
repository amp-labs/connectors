package xero

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

var _ connectors.SearchConnector = &Connector{}

func eqFilters(fieldValues ...any) common.SearchFilter {
	var filters []common.FieldFilter

	for i := 0; i < len(fieldValues); i += 2 {
		filters = append(filters, common.FieldFilter{
			FieldName: fieldValues[i].(string), //nolint:forcetypeassert
			Operator:  common.FilterOperatorEQ,
			Value:     fieldValues[i+1],
		})
	}

	return common.SearchFilter{FieldFilters: filters}
}

func TestSearch(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseContacts := testutils.DataFromFile(t, "contacts.json")
	responseInvoices := []byte(`{
		"pagination": {"page": 1, "pageSize": 300, "pageCount": 1, "itemCount": 1},
		"Invoices": [{"InvoiceID": "inv-1", "InvoiceNumber": "INV-0001", "Status": "AUTHORISED"}]
	}`)

	responseInvoicesFirstOfTwo := []byte(`{
		"pagination": {"page": 1, "pageSize": 1, "pageCount": 2, "itemCount": 2},
		"Invoices": [{"InvoiceID": "inv-1", "Status": "AUTHORISED"}]
	}`)
	responseInvoicesSecondOfTwo := []byte(`{
		"pagination": {"page": 2, "pageSize": 1, "pageCount": 2, "itemCount": 2},
		"Invoices": [{"InvoiceID": "inv-2", "Status": "AUTHORISED"}]
	}`)

	tests := []testconn.TestCaseSearch{
		{
			Name: "Only contacts and invoices are searchable",
			Input: common.SearchParams{
				ObjectName: "accounts",
				Fields:     connectors.Fields("AccountID"),
				Filter:     eqFilters("Name", "Sales"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Raw filters are rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("ContactID"),
				RawFilter:  &common.RawFilter{Type: "where", Filter: `Name=="x"`},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "A field filtered twice through a dedicated param is rejected",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("InvoiceID"),
				Filter:     eqFilters("Status", "DRAFT", "status", "AUTHORISED"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errRepeatedFilterField},
		},
		{
			Name: "A field filtered twice through where is AND-joined",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("InvoiceID"),
				Filter:     eqFilters("Type", "ACCREC", "Type", "ACCPAY"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api.xro/2.0/Invoices"),
					mockcond.QueryParam("where", `Type=="ACCREC" AND Type=="ACCPAY"`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{"Invoices": []}`)),
			}.Server(),
			Expected: &common.SearchResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
		},
		{
			Name: "Contact email goes into where, contact ID into IDs",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("ContactID", "EmailAddress"),
				Filter: eqFilters(
					"ContactID", "bd2270c3-8706-4c11-9cfb-000b551c3f51",
					"EmailAddress", "a.dutchess@abclimited.com",
				),
				Limit: 5,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api.xro/2.0/Contacts"),
					mockcond.QueryParam("IDs", "bd2270c3-8706-4c11-9cfb-000b551c3f51"),
					mockcond.QueryParam("where", `EmailAddress=="a.dutchess@abclimited.com"`),
					mockcond.QueryParam("page", "1"),
					mockcond.QueryParam("pageSize", "5"),
					mockcond.Header(http.Header{"Xero-Tenant-Id": []string{""}}),
				},
				Then: mockserver.Response(http.StatusOK, responseContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"contactid":    "bd2270c3-8706-4c11-9cfb-000b551c3f51",
						"emailaddress": "a.dutchess@abclimited.com",
					},
					Raw: map[string]any{"Name": "ABC Limited"},
				}},
				Done: true,
			},
		},
		{
			Name: "Invoice number, contact and status use dedicated params; other fields go into where",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("InvoiceID"),
				Filter: eqFilters(
					"InvoiceNumber", "INV-0001",
					"Contact.ContactID", "c-1",
					"Status", "AUTHORISED",
					"Type", "ACCREC",
					"HasAttachments", false,
				),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api.xro/2.0/Invoices"),
					mockcond.QueryParam("InvoiceNumbers", "INV-0001"),
					mockcond.QueryParam("ContactIDs", "c-1"),
					mockcond.QueryParam("Statuses", "AUTHORISED"),
					mockcond.QueryParam("where", `Type=="ACCREC" AND HasAttachments==false`),
					mockcond.QueryParam("pageSize", "300"),
				},
				Then: mockserver.Response(http.StatusOK, responseInvoices),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"invoiceid": "inv-1"},
					Raw:    map[string]any{"InvoiceNumber": "INV-0001"},
				}},
				Done: true,
			},
		},
		{
			Name: "First of several pages returns the next page number",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("InvoiceID"),
				Filter:     eqFilters("Status", "AUTHORISED"),
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api.xro/2.0/Invoices"),
					mockcond.QueryParam("Statuses", "AUTHORISED"),
					mockcond.QueryParam("page", "1"),
					mockcond.QueryParam("pageSize", "1"),
				},
				Then: mockserver.Response(http.StatusOK, responseInvoicesFirstOfTwo),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"invoiceid": "inv-1"},
					Raw:    map[string]any{"InvoiceID": "inv-1"},
				}},
				NextPage: "2",
				Done:     false,
			},
		},
		{
			Name: "Next page keeps the filters and page size",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("InvoiceID"),
				Filter:     eqFilters("Status", "AUTHORISED"),
				Limit:      1,
				NextPage:   "2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api.xro/2.0/Invoices"),
					mockcond.QueryParam("Statuses", "AUTHORISED"),
					mockcond.QueryParam("page", "2"),
					mockcond.QueryParam("pageSize", "1"),
				},
				Then: mockserver.Response(http.StatusOK, responseInvoicesSecondOfTwo),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"invoiceid": "inv-2"},
					Raw:    map[string]any{"InvoiceID": "inv-2"},
				}},
				Done: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
