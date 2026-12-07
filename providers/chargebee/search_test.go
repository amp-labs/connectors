package chargebee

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

	responseCustomers := testutils.DataFromFile(t, "customers.json")
	responseSubscriptionsFirstPage := []byte(`{
		"list": [{"subscription": {"id": "sub-1", "customer_id": "cus-1", "status": "active"}}],
		"next_offset": "[\"1517505747000\",\"230000000\"]"
	}`)
	responseSubscriptionsLastPage := []byte(`{
		"list": [{"subscription": {"id": "sub-2", "customer_id": "cus-1", "status": "active"}}]
	}`)

	tests := []testconn.TestCaseSearch{
		{
			Name: "Only customers, invoices and subscriptions are searchable",
			Input: common.SearchParams{
				ObjectName: "coupons",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("name", "x"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Raw filters are rejected",
			Input: common.SearchParams{
				ObjectName: "customers",
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{Type: "chargebee", Filter: "email[is]=x"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Each filter becomes an [is] query param, field names matched case-insensitively",
			Input: common.SearchParams{
				ObjectName: "customers",
				Fields:     connectors.Fields("id", "email"),
				Filter:     eqFilters("Email", "john@test.com", "phone", "+1 555 0100", "auto_close_invoices", false),
				Limit:      5,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/customers"),
					mockcond.QueryParam("email[is]", "john@test.com"),
					mockcond.QueryParam("phone[is]", "+1 555 0100"),
					mockcond.QueryParam("auto_close_invoices[is]", "false"),
					mockcond.QueryParam("limit", "5"),
					mockcond.QueryParamsMissing("offset"),
				},
				Then: mockserver.Response(http.StatusOK, responseCustomers),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": "__test__KyVnHhSBWlC1T2cj", "email": "john@test.com"},
					Raw:    map[string]any{"first_name": "John"},
					Id:     "__test__KyVnHhSBWlC1T2cj",
				}},
				Done: true,
			},
		},
		{
			Name: "Fields Chargebee would silently ignore are rejected",
			Input: common.SearchParams{
				ObjectName: "customers",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("net_term_days", float64(0)),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errFieldNotFilterable},
		},
		{
			Name: "A field filtered twice is rejected instead of keeping only the last value",
			Input: common.SearchParams{
				ObjectName: "subscriptions",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("status", "active", "Status", "cancelled"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errRepeatedFilterField},
		},
		{
			Name: "Non-scalar values are rejected",
			Input: common.SearchParams{
				ObjectName: "subscriptions",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("status", []any{"active", "paused"}),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errUnsupportedFilterValue},
		},
		{
			Name: "Numbers are sent without exponent form",
			Input: common.SearchParams{
				ObjectName: "invoices",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("total", float64(1700000000)),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/invoices"),
					mockcond.QueryParam("total[is]", "1700000000"),
					mockcond.QueryParam("limit", "100"),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{"list": []}`)),
			}.Server(),
			Expected: &common.SearchResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
		},
		{
			Name: "First page returns Chargebee's next offset",
			Input: common.SearchParams{
				ObjectName: "subscriptions",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("customer_id", "cus-1", "status", "active"),
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/subscriptions"),
					mockcond.QueryParam("customer_id[is]", "cus-1"),
					mockcond.QueryParam("status[is]", "active"),
					mockcond.QueryParam("limit", "1"),
				},
				Then: mockserver.Response(http.StatusOK, responseSubscriptionsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": "sub-1"},
					Raw:    map[string]any{"customer_id": "cus-1"},
				}},
				NextPage: `["1517505747000","230000000"]`,
				Done:     false,
			},
		},
		{
			Name: "Next page sends the offset and keeps the filters and page size",
			Input: common.SearchParams{
				ObjectName: "subscriptions",
				Fields:     connectors.Fields("id"),
				Filter:     eqFilters("customer_id", "cus-1", "status", "active"),
				Limit:      1,
				NextPage:   `["1517505747000","230000000"]`,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/subscriptions"),
					mockcond.QueryParam("customer_id[is]", "cus-1"),
					mockcond.QueryParam("status[is]", "active"),
					mockcond.QueryParam("limit", "1"),
					mockcond.QueryParam("offset", `["1517505747000","230000000"]`),
				},
				Then: mockserver.Response(http.StatusOK, responseSubscriptionsLastPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": "sub-2"},
					Raw:    map[string]any{"customer_id": "cus-1"},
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
