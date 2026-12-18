package dynamicscrm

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

// Search action is dispatched through this interface.
var _ connectors.SearchConnector = &Connector{}

func TestSearch(t *testing.T) { // nolint:funlen,maintidx
	t.Parallel()

	const (
		contactID = "cdcfa450-cb0c-ea11-a813-000d3a1b1223"
		caseID    = "c3fe1e2b-76f9-f111-a2d0-000d3a33c587"
	)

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
				Filter:     equalsFilter("contactid", contactID),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name: "A filter is required",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Raw filters are not supported",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				RawFilter:  &common.RawFilter{Type: "odata", Filter: "emailaddress1 eq 'jane@example.com'"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Object without lookups cannot be searched",
			Input: common.SearchParams{
				ObjectName: "accounts",
				Fields:     connectors.Fields("accountid"),
				Filter:     equalsFilter("accountid", contactID),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Contacts cannot be searched by case number",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("ticketnumber", "CAS-01000-D8R8R6"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchField},
		},
		{
			Name: "Cases cannot be searched by email",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("emailaddress1", "jane@example.com"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchField},
		},
		{
			Name: "Only the equality operator is supported",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{{
						FieldName: "emailaddress1",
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
				Fields:     connectors.Fields("contactid"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{
						{FieldName: "emailaddress1", Operator: common.FilterOperatorEQ, Value: "jane@example.com"},
						{FieldName: "telephone1", Operator: common.FilterOperatorEQ, Value: "614-555-0123"},
					},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrUnsupportedSearchFilterCombination},
		},
		{
			Name: "Filter value must be a string",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("telephone1", float64(6145550123)),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Filter value cannot be blank",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("emailaddress1", "   "),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Identifier must be a GUID",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("_customerid_value", "42"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchValue},
		},
		{
			Name: "Contact is found by id",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("fullname"),
				Filter:     equalsFilter("contactid", " "+contactID+" "),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "contactid eq "+contactID),
					mockcond.QueryParam("$select", "fullname"),
					mockcond.Header(http.Header{"Prefer": []string{"odata.maxpagesize=100"}}),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{
					"contactid": "`+contactID+`", "fullname": "Heriberto Nathan", "@odata.etag": "W/\"6410990\""
				}]}`),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"fullname": "Heriberto Nathan"},
					Raw:    map[string]any{"@odata.etag": `W/"6410990"`},
					Id:     contactID,
				}},
				Done: true,
			},
		},
		{
			Name: "Contact is found by email, a quote in the value is escaped",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("emailaddress1", "o'brien@example.com"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "emailaddress1 eq 'o''brien@example.com'"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"contactid": "`+contactID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Contact is found by mobile phone",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("mobilephone", "614-555-0124"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "mobilephone eq '614-555-0124'"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"contactid": "`+contactID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Contact that does not exist produces an empty result",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("telephone1", "6145550123"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "telephone1 eq '6145550123'"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": []}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Case is found by id given in any GUID format",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("incidentid", "{C3FE1E2B-76F9-F111-A2D0-000D3A33C587}"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$filter", "incidentid eq "+caseID),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"incidentid": "`+caseID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Case is found by case number",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid", "ticketnumber"),
				Filter:     equalsFilter("ticketnumber", "CAS-01000-D8R8R6"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$filter", "ticketnumber eq 'CAS-01000-D8R8R6'"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{
					"incidentid": "`+caseID+`", "ticketnumber": "CAS-01000-D8R8R6"
				}]}`),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"incidentid": caseID, "ticketnumber": "CAS-01000-D8R8R6"},
					Raw:    map[string]any{"incidentid": caseID},
					Id:     caseID,
				}},
				Done: true,
			},
		},
		{
			Name: "Cases of a customer are found, honouring the limit",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("_customerid_value", "CDCFA450-CB0C-EA11-A813-000D3A1B1223"),
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$filter", "_customerid_value eq "+contactID),
					mockcond.Header(http.Header{"Prefer": []string{"odata.maxpagesize=1"}}),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"value": [{"incidentid": "`+caseID+`"}],
					"@odata.nextLink": "https://org.api.crm.dynamics.com/api/data/v9.2/incidents?$skiptoken=page2"
				}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows:     1,
				NextPage: "https://org.api.crm.dynamics.com/api/data/v9.2/incidents?$skiptoken=page2",
				Done:     false,
			},
		},
		{
			Name: "Next page of cases is followed",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("_customerid_value", contactID),
				NextPage:   testconn.URLTestServer + "/api/data/v9.2/incidents?$skiptoken=page2",
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$skiptoken", "page2"),
					mockcond.Header(http.Header{"Prefer": []string{"odata.maxpagesize=1"}}),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"incidentid": "`+caseID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Cases of a primary contact are found",
			Input: common.SearchParams{
				ObjectName: "incidents",
				Fields:     connectors.Fields("incidentid"),
				Filter:     equalsFilter("_primarycontactid_value", contactID),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$filter", "_primarycontactid_value eq "+contactID),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"incidentid": "`+caseID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Provider error is returned",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("emailaddress1", "jane@example.com"),
			},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusForbidden, `{
					"error": {
						"code": "0x80042f09",
						"message": "The user has not been assigned any roles."
					}
				}`),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrForbidden, testutils.StringError("The user has not been assigned any roles."),
			},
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

func equalsFilter(fieldName string, value any) common.SearchFilter {
	return common.SearchFilter{
		FieldFilters: []common.FieldFilter{{
			FieldName: fieldName,
			Operator:  common.FilterOperatorEQ,
			Value:     value,
		}},
	}
}
