package zendesksupport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
)

// Search action is dispatched through this interface.
var _ connectors.SearchConnector = &Connector{}

func TestSearch(t *testing.T) { // nolint:funlen,maintidx
	t.Parallel()

	tests := []testconn.TestCaseSearch{
		{
			Name:         "Search object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name: "At least one field is requested",
			Input: common.SearchParams{
				ObjectName: "users",
				Filter:     equalsFilter("id", "1"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name: "A filter is required",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Raw filters are not supported",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{Type: "query", Filter: "email:jane@example.com"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Object without lookups cannot be searched",
			Input: common.SearchParams{
				ObjectName: "organizations",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "1"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Users cannot be searched by requester",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", "1"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchField},
		},
		{
			Name: "Tickets cannot be searched by email",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("email", "jane@example.com"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchField},
		},
		{
			Name: "Only the equality operator is supported",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{{
						FieldName: "email",
						Operator:  common.FilterOperator("contains"),
						Value:     "example.com",
					}},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchOperator},
		},
		{
			Name: "Only one filter is accepted",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{
						{FieldName: "email", Operator: common.FilterOperatorEQ, Value: "jane@example.com"},
						{FieldName: "phone", Operator: common.FilterOperatorEQ, Value: "+15555550100"},
					},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchFilterCombination},
		},
		{
			Name: "Filter value must be a string",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", float64(7001)),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Filter value cannot be blank",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("email", "  "),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Identifier must be numeric",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", "42/tickets"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Value cannot escape the quoted search term",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("email", `jane@example.com" role:admin "`),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "User is found by id",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id", "name"),
				Filter:     equalsFilter("id", "7001"),
			},
			Server: lookupServer(
				mockcond.Path("/api/v2/users/7001"),
				mockserver.ResponseString(http.StatusOK, `{
					"user": {"id": 7001, "name": "Jane Doe", "email": "jane@example.com"}
				}`),
			),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": float64(7001), "name": "Jane Doe"},
					Raw:    map[string]any{"email": "jane@example.com"},
					Id:     "7001",
				}},
				Done: true,
			},
		},
		{
			Name: "User that does not exist produces empty result",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "7002"),
			},
			Server: lookupServer(
				mockcond.Path("/api/v2/users/7002"),
				mockserver.ResponseString(http.StatusNotFound, `{
					"error": "RecordNotFound", "description": "Not found"
				}`),
			),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "User is found by email using a property scoped query",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id", "email"),
				Filter:     equalsFilter("email", "jane@example.com"),
			},
			Server: lookupServer(
				mockcond.And{
					mockcond.Path("/api/v2/users/search"),
					mockcond.QueryParam("query", `email:"jane@example.com"`),
					mockcond.QueryParam("per_page", "100"),
				},
				mockserver.ResponseString(http.StatusOK, `{
					"users": [{"id": 7001, "email": "jane@example.com"}],
					"next_page": null, "previous_page": null, "count": 1
				}`),
			),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": float64(7001), "email": "jane@example.com"},
					Raw:    map[string]any{"id": float64(7001)},
					Id:     "7001",
				}},
				Done: true,
			},
		},
		{
			Name: "Formatted phone is searched as one quoted term, honouring the limit",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("phone", "+1 (555) 555-0100"),
				Limit:      1,
			},
			Server: lookupServer(
				mockcond.And{
					mockcond.Path("/api/v2/users/search"),
					mockcond.QueryParam("query", `phone:"+1 (555) 555-0100"`),
					mockcond.QueryParam("per_page", "1"),
				},
				mockserver.ResponseString(http.StatusOK, `{
					"users": [{"id": 7001}],
					"next_page": "https://test.zendesk.com/api/v2/users/search.json?page=2&per_page=1&query=phone%3A%22%2B1+%28555%29+555-0100%22",
					"count": 2
				}`),
			),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows:     1,
				NextPage: "https://test.zendesk.com/api/v2/users/search.json?page=2&per_page=1&query=phone%3A%22%2B1+%28555%29+555-0100%22",
				Done:     false,
			},
		},
		{
			Name: "Next page of user search is followed",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("phone", "+15555550100"),
				NextPage:   testconn.URLTestServer + "/api/v2/users/search.json?page=2&per_page=1",
			},
			Server: lookupServer(
				mockcond.And{
					mockcond.Path("/api/v2/users/search.json"),
					mockcond.QueryParam("page", "2"),
				},
				mockserver.ResponseString(http.StatusOK, `{
					"users": [{"id": 7003}],
					"next_page": null, "count": 2
				}`),
			),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Ticket is found by id with custom fields named as in Read",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id", "subject", "Customer Type"),
				Filter:     equalsFilter("id", "35436"),
			},
			Server: lookupServer(
				mockcond.Path("/api/v2/tickets/35436"),
				mockserver.ResponseString(http.StatusOK, `{
					"ticket": {
						"id": 35436, "subject": "Help, my printer is on fire!", "requester_id": 7001,
						"custom_fields": [{"id": 900, "value": "premium_customer"}]
					}
				}`),
			),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":            float64(35436),
						"subject":       "Help, my printer is on fire!",
						"customer type": "premium_customer",
					},
					Raw: map[string]any{
						"custom_fields": []any{map[string]any{"id": float64(900), "value": "premium_customer"}},
					},
					Id: "35436",
				}},
				Done: true,
			},
		},
		{
			Name: "Tickets of a requester are listed with cursor pagination",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id", "requester_id"),
				Filter:     equalsFilter("requester_id", "7001"),
			},
			Server: lookupServer(
				mockcond.And{
					mockcond.Path("/api/v2/users/7001/tickets/requested"),
					mockcond.QueryParam("page[size]", "100"),
				},
				mockserver.ResponseString(http.StatusOK, `{
					"tickets": [{"id": 35436, "requester_id": 7001}, {"id": 35437, "requester_id": 7001}],
					"meta": {"has_more": true, "after_cursor": "xyz"},
					"links": {"next": "https://test.zendesk.com/api/v2/users/7001/tickets/requested.json?page%5Bafter%5D=xyz&page%5Bsize%5D=100"}
				}`),
			),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows:     2,
				NextPage: "https://test.zendesk.com/api/v2/users/7001/tickets/requested.json?page%5Bafter%5D=xyz&page%5Bsize%5D=100", // nolint:lll
				Done:     false,
			},
		},
		{
			Name: "Tickets of a requester that does not exist produce empty result",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", "7002"),
			},
			Server: lookupServer(
				mockcond.Path("/api/v2/users/7002/tickets/requested"),
				mockserver.ResponseString(http.StatusNotFound, `{
					"error": "RecordNotFound", "description": "Not found"
				}`),
			),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Provider errors other than not found are returned",
			Input: common.SearchParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "7001"),
			},
			Server: lookupServer(
				mockcond.Path("/api/v2/users/7001"),
				mockserver.ResponseString(http.StatusForbidden, `{
					"error": "Forbidden", "description": "You do not have access to this page"
				}`),
			),
			ExpectedErrs: []error{common.ErrForbidden},
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}

// lookupServer responds to the lookup request and serves the custom ticket fields model,
// which is requested whenever tickets are returned.
func lookupServer(lookup mockcond.Condition, then http.HandlerFunc) *httptest.Server {
	return mockserver.Switch{
		Setup: mockserver.ContentJSON(),
		Cases: []mockserver.Case{{
			If:   mockcond.Path("/api/v2/ticket_fields"),
			Then: mockserver.ResponseString(http.StatusOK, `{"ticket_fields": [{"id": 900, "type": "tagger", "title": "Customer Type"}]}`), // nolint:lll
		}, {
			If:   lookup,
			Then: then,
		}},
	}.Server()
}

func equalsFilter(field string, value any) common.SearchFilter {
	return common.SearchFilter{
		FieldFilters: []common.FieldFilter{{
			FieldName: field,
			Operator:  common.FilterOperatorEQ,
			Value:     value,
		}},
	}
}
