package freshdesk

import (
	"net/http"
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
				ObjectName: "contacts",
				Filter:     equalsFilter("id", "1"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name: "A filter is required",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Raw filters are not supported",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{Type: "query", Filter: "email:'jane@example.com'"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Object without lookups cannot be searched",
			Input: common.SearchParams{
				ObjectName: "companies",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "1"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Contacts cannot be searched by requester",
			Input: common.SearchParams{
				ObjectName: "contacts",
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
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{{
						FieldName: "email",
						Operator:  "contains",
						Value:     "jane",
					}},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchOperator},
		},
		{
			Name: "Only one filter is accepted",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{
						{FieldName: "email", Operator: common.FilterOperatorEQ, Value: "jane@example.com"},
						{FieldName: "phone", Operator: common.FilterOperatorEQ, Value: "+15555550123"},
					},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchFilterCombination},
		},
		{
			Name: "Filter value of a field other than an identifier must be a string",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("phone", float64(15555550123)),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Identifier given as a number must be whole",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", 42.5),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Identifier given as a number cannot be negative",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", -7001),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Filter value cannot be blank",
			Input: common.SearchParams{
				ObjectName: "contacts",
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
				Filter:     equalsFilter("requester_id", "jane"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Contact is found by id",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id", "name"),
				Filter:     equalsFilter("id", "7001"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/contacts/7001"),
				Then: mockserver.ResponseString(http.StatusOK, `{
					"id": 7001, "name": "Jane Doe", "email": "jane@example.com"
				}`),
			}.Server(),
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
			Name: "Contact that does not exist produces empty result",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "7002"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/contacts/7002"),
				Then:  mockserver.Response(http.StatusNotFound),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Contact is found by email using the list filter",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id", "email"),
				Filter:     equalsFilter("email", "jane@example.com"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/contacts"),
					mockcond.QueryParam("email", "jane@example.com"),
					mockcond.QueryParam("per_page", "100"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `[{"id": 7001, "email": "jane@example.com"}]`),
			}.Server(),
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
			Name: "Contact is found by mobile, honouring the limit",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("mobile", "+15555550199"),
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/contacts"),
					mockcond.QueryParam("mobile", "+15555550199"),
					mockcond.QueryParam("per_page", "1"),
				},
				Then: mockserver.ResponseChainedFuncs(
					mockserver.Header("Link",
						`<https://slot.freshdesk.com/api/v2/contacts?mobile=%2B15555550199&per_page=1&page=2>; rel="next"`),
					mockserver.ResponseString(http.StatusOK, `[{"id": 7001}]`),
				),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows:     1,
				NextPage: "https://slot.freshdesk.com/api/v2/contacts?mobile=%2B15555550199&per_page=1&page=2",
				Done:     false,
			},
		},
		{
			Name: "Next page of contacts is followed",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("phone", "+15555550123"),
				NextPage:   testconn.URLTestServer + "/api/v2/contacts?phone=%2B15555550123&per_page=1&page=2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/contacts"),
					mockcond.QueryParam("page", "2"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `[{"id": 7003}]`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Ticket is found by id",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id", "subject"),
				Filter:     equalsFilter("id", "42"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/tickets/42"),
				Then: mockserver.ResponseString(http.StatusOK, `{
					"id": 42, "subject": "Printer is on fire", "requester_id": 7001
				}`),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": float64(42), "subject": "Printer is on fire"},
					Raw:    map[string]any{"requester_id": float64(7001)},
					Id:     "42",
				}},
				Done: true,
			},
		},
		{
			Name: "Tickets of a requester are listed beyond the default 30 days window",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", "7001"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/tickets"),
					mockcond.QueryParam("requester_id", "7001"),
					mockcond.QueryParam("updated_since", "1970-01-01T00:00:00Z"),
					mockcond.QueryParam("per_page", "100"),
				},
				Then: mockserver.ResponseChainedFuncs(
					mockserver.Header("Link",
						`<https://slot.freshdesk.com/api/v2/tickets?requester_id=7001&per_page=100&updated_since=1970-01-01T00:00:00Z&page=2>; rel="next"`),
					mockserver.ResponseString(http.StatusOK, `[{"id": 42}, {"id": 41}]`),
				),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows:     2,
				NextPage: "https://slot.freshdesk.com/api/v2/tickets?requester_id=7001&per_page=100&updated_since=1970-01-01T00:00:00Z&page=2",
				Done:     false,
			},
		},
		{
			Name: "Ticket is found by id given as an integer",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", 42),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/tickets/42"),
				Then:  mockserver.ResponseString(http.StatusOK, `{"id": 42}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Tickets of a requester given as a JSON number are listed",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", float64(43012345678)),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v2/tickets"),
					mockcond.QueryParam("requester_id", "43012345678"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `[{"id": 42}]`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Tickets of a requester that does not exist produce empty result",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("requester_id", "7002"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/tickets"),
				Then: mockserver.ResponseString(http.StatusBadRequest, `{
					"description": "Validation failed",
					"errors": [{
						"field": "requester_id",
						"message": "There is no contact matching the given requester_id",
						"code": "invalid_value"
					}]
				}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Invalid email is reported by the provider",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("email", "jane"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/contacts"),
				Then: mockserver.ResponseString(http.StatusBadRequest, `{
					"description": "Validation failed",
					"errors": [{
						"field": "email",
						"message": "It should be in the 'valid email address' format",
						"code": "invalid_value"
					}]
				}`),
			}.Server(),
			ExpectedErrs: []error{common.ErrCaller},
		},
		{
			Name: "Provider errors other than not found are returned",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     equalsFilter("id", "7001"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/api/v2/contacts/7001"),
				Then: mockserver.ResponseString(http.StatusForbidden, `{
					"code": "access_denied", "message": "You are not authorized to perform this action."
				}`),
			}.Server(),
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

func equalsFilter(field string, value any) common.SearchFilter {
	return common.SearchFilter{
		FieldFilters: []common.FieldFilter{{
			FieldName: field,
			Operator:  common.FilterOperatorEQ,
			Value:     value,
		}},
	}
}
