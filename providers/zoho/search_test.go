package zoho

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

var _ connectors.SearchConnector = &Connector{}

func deskEquals(pairs ...string) common.SearchFilter {
	filters := make([]common.FieldFilter, 0, len(pairs)/2) //nolint:mnd

	for i := 0; i+1 < len(pairs); i += 2 {
		filters = append(filters, common.FieldFilter{
			FieldName: pairs[i],
			Operator:  common.FilterOperatorEQ,
			Value:     pairs[i+1],
		})
	}

	return common.SearchFilter{FieldFilters: filters}
}

func TestSearchDesk(t *testing.T) { //nolint:funlen,maintidx
	t.Parallel()

	contactsResponse := testutils.DataFromFile(t, "desk-contacts-search.json")
	ticketsResponse := testutils.DataFromFile(t, "desk-tickets-search.json")

	tests := []testconn.TestCaseSearch{
		{
			Name:         "Object name is required",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name: "At least one field is requested",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Filter:     deskEquals("email", "jane@zylker.com"),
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
			Name: "Raw filters are not accepted",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Accounts are not searchable",
			Input: common.SearchParams{
				ObjectName: "accounts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("accountName", "Zylker"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Undocumented search field is rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("ticketNumber", "101"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchFieldNotSupported},
		},
		{
			Name: "Operators other than equality are rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "email", Operator: "gt", Value: "a",
				}}},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchOperatorNotSupported},
		},
		{
			Name: "Non-string values are rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "id", Operator: common.FilterOperatorEQ, Value: 1473556000000440001,
				}}},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchValueNotString},
		},
		{
			Name: "A comma would make Zoho search for either part",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("accountName", "Acme, Inc."),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchValueNotSupported},
		},
		{
			Name: "A wildcard is rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("phone", "*9646"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchValueNotSupported},
		},
		{
			Name: "An empty-check placeholder is rejected",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("email", "${notEmpty}"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{errSearchValueNotSupported},
		},
		{
			Name: "No matches answers 204 and yields an empty result",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("phone", "+1 555 0199"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v1/contacts/search"),
					mockcond.QueryParam("phone", "+1 555 0199"),
				},
				Then: mockserver.Response(http.StatusNoContent),
			}.Server(),
			Expected: &common.SearchResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
		},
		{
			Name: "Contacts by email, a full page links to the next one",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id", "email", "firstName"),
				Filter:     deskEquals("email", "jane@zylker.com"),
				Limit:      2,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v1/contacts/search"),
					mockcond.QueryParam("email", "jane@zylker.com"),
					mockcond.QueryParam("from", "0"),
					mockcond.QueryParam("limit", "2"),
				},
				Then: mockserver.Response(http.StatusOK, contactsResponse),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 2,
				Data: []common.ReadResultRow{
					{
						Id: "1892000000042032",
						Fields: map[string]any{
							"id":        "1892000000042032",
							"email":     "jane@zylker.com",
							"firstname": "Jane",
						},
						Raw: map[string]any{"phone": "+1 555 0100"},
					},
					{
						Id:     "1892000000042034",
						Fields: map[string]any{"firstname": "Janet"},
						Raw:    map[string]any{"mobile": "+1 555 0101"},
					},
				},
				NextPage: testconn.URLTestServer +
					"/api/v1/contacts/search?email=jane%40zylker.com&from=2&limit=2",
				Done: false,
			},
		},
		{
			Name: "Tickets by number and contact, a short page is the last one",
			Input: common.SearchParams{
				ObjectName: "tickets",
				Fields:     connectors.Fields("id", "ticketNumber", "status"),
				Filter:     deskEquals("ticketNumber", "101", "contactId", "1892000000042032"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v1/tickets/search"),
					mockcond.QueryParam("ticketNumber", "101"),
					mockcond.QueryParam("contactId", "1892000000042032"),
					mockcond.QueryParam("from", "0"),
					mockcond.QueryParam("limit", "100"),
				},
				Then: mockserver.Response(http.StatusOK, ticketsResponse),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id: "1892000000093001",
					Fields: map[string]any{
						"id":           "1892000000093001",
						"ticketnumber": "101",
						"status":       "Open",
					},
					Raw: map[string]any{"subject": "Order delayed"},
				}},
				NextPage: "",
				Done:     true,
			},
		},
		{
			Name: "Next page token is followed as given",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("id"),
				Filter:     deskEquals("email", "jane@zylker.com"),
				NextPage: testconn.URLTestServer +
					"/api/v1/contacts/search?email=jane%40zylker.com&from=2&limit=2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v1/contacts/search"),
					mockcond.QueryParam("from", "2"),
				},
				Then: mockserver.Response(http.StatusOK, contactsResponse),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows: 2,
				NextPage: testconn.URLTestServer +
					"/api/v1/contacts/search?email=jane%40zylker.com&from=4&limit=2",
				Done: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestDeskConnector(tt.Server.URL)
			})
		})
	}
}

func TestSearchOutsideDesk(t *testing.T) {
	t.Parallel()

	conn, err := NewConnector(WithAuthenticatedClient(mockutils.NewClient()))
	if err != nil {
		t.Fatal(err)
	}

	_, err = conn.Search(t.Context(), &common.SearchParams{
		ObjectName: "Contacts",
		Fields:     connectors.Fields("id"),
		Filter:     deskEquals("Email", "jane@zylker.com"),
	})
	if err == nil {
		t.Fatal("expected Search to be refused outside the Desk module")
	}
}

func TestDeskSearchStopsAtFiveThousand(t *testing.T) {
	t.Parallel()

	const fullPage = `{"data":[` +
		`{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"},{"id":"5"},` +
		`{"id":"6"},{"id":"7"},{"id":"8"},{"id":"9"},{"id":"10"}]}`

	server := mockserver.Fixed{
		Setup:  mockserver.ContentJSON(),
		Always: mockserver.Response(http.StatusOK, []byte(fullPage)),
	}.Server()
	defer server.Close()

	conn, err := constructTestDeskConnector(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	res, err := conn.Search(t.Context(), &common.SearchParams{
		ObjectName: "contacts",
		Fields:     connectors.Fields("id"),
		Filter:     deskEquals("email", "jane@zylker.com"),
		NextPage:   common.NextPageToken(server.URL + "/api/v1/contacts/search?email=x&from=4990&limit=10"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if !res.Done || res.NextPage != "" {
		t.Fatalf("expected the last reachable page, got done=%v next=%q", res.Done, res.NextPage)
	}
}

func constructTestDeskConnector(serverURL string) (*Connector, error) {
	connector, err := NewConnector(
		WithAuthenticatedClient(mockutils.NewClient()),
		WithModule(providers.ModuleZohoDesk),
	)
	if err != nil {
		return nil, err
	}

	connector.setBaseURL(mockutils.ReplaceURLOrigin(connector.HTTPClient().Base, serverURL))

	return connector, nil
}
