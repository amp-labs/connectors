package getresponse

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
)

var _ connectors.SearchConnector = (*Connector)(nil)

func eqSearch(fieldValues ...any) common.SearchFilter {
	filters := make([]common.FieldFilter, 0, len(fieldValues)/2)

	for index := 0; index < len(fieldValues); index += 2 {
		filters = append(filters, common.FieldFilter{
			FieldName: fieldValues[index].(string), //nolint:forcetypeassert
			Operator:  common.FilterOperatorEQ,
			Value:     fieldValues[index+1],
		})
	}

	return common.SearchFilter{FieldFilters: filters}
}

func TestSearch(t *testing.T) { //nolint:funlen
	t.Parallel()

	singleContact := []byte(`{
		"contactId": "pV3r",
		"name": "John Doe",
		"email": "john.doe@example.com",
		"campaign": {"campaignId": "C", "name": "Promo campaign"}
	}`)

	contactList := []byte(`[
		{
			"contactId": "pV3r",
			"email": "john.doe@example.com",
			"campaign": {"campaignId": "C"}
		}
	]`)

	tests := []testconn.TestCaseSearch{
		{
			Name: "Only contacts are searchable",
			Input: common.SearchParams{
				ObjectName: "campaigns",
				Fields:     connectors.Fields("campaignId"),
				Filter:     eqSearch("name", "Test"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Raw filters are rejected",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId"),
				RawFilter:  &common.RawFilter{Type: "getResponse", Filter: "query"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name:         "At least one search filter is required",
			Input:        common.SearchParams{ObjectName: objectContacts, Fields: connectors.Fields("contactId")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Only one filter is supported",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("email"),
				Filter:     eqSearch("email", "a@test.com", "campaignId", "C"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errMultipleSearchFilters},
		},
		{
			Name: "Unsupported search field",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("name"),
				Filter:     eqSearch("name", "John"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errUnsupportedSearchField},
		},
		{
			Name: "Search by contactId uses GET /contacts/{id}",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId", "email"),
				Filter:     eqSearch("contactId", "pV3r"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v3/contacts/pV3r"),
				},
				Then: mockserver.Response(http.StatusOK, singleContact),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "pV3r",
					Fields: map[string]any{"email": "john.doe@example.com"},
					Raw:    map[string]any{"name": "John Doe"},
				}},
				Done: true,
			},
		},
		{
			Name: "Search by id alias uses GET /contacts/{id}",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId"),
				Filter:     eqSearch("id", "pV3r"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v3/contacts/pV3r"),
				},
				Then: mockserver.Response(http.StatusOK, singleContact),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Missing contact returns empty result",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId"),
				Filter:     eqSearch("contactId", "missing"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v3/contacts/missing"),
				},
				Then: mockserver.Response(http.StatusNotFound),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Search by email uses query and exactMatch",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId", "email"),
				Filter:     eqSearch("email", "john.doe@example.com"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v3/contacts"),
					mockcond.QueryParam("query[email]", "john.doe@example.com"),
					mockcond.QueryParam("additionalFlags", exactMatchFlag),
					mockcond.QueryParam(pageKey, "1"),
				},
				Then: mockserver.Response(http.StatusOK, contactList),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "pV3r",
					Fields: map[string]any{"email": "john.doe@example.com"},
					Raw:    map[string]any{"contactId": "pV3r"},
				}},
				Done: true,
			},
		},
		{
			Name: "Search by campaignId uses query[campaignId]",
			Input: common.SearchParams{
				ObjectName: objectContacts,
				Fields:     connectors.Fields("contactId"),
				Filter:     eqSearch("campaignId", "C"),
				Limit:      50,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v3/contacts"),
					mockcond.QueryParam("query[campaignId]", "C"),
					mockcond.QueryParam(pageSizeKey, "50"),
					mockcond.QueryParam(pageKey, "1"),
				},
				Then: mockserver.Response(http.StatusOK, contactList),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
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
