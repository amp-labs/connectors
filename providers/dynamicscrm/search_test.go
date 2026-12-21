package dynamicscrm

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
	"gotest.tools/v3/assert"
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
			Name: "Field filters and a raw filter cannot be combined",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("contactid", contactID),
				RawFilter:  odataFilter("emailaddress1 eq 'jane@example.com'"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrSearchFiltersCombined},
		},
		{
			Name: "Object without a known identifier cannot be searched",
			Input: common.SearchParams{
				ObjectName: "accounts",
				Fields:     connectors.Fields("accountid"),
				Filter:     equalsFilter("accountid", contactID),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Only the equality operator is supported",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{{
						FieldName: "emailaddress1",
						Operator:  common.FilterOperatorIn,
						Value:     []string{"jane@example.com"},
					}},
				},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrSearchFilterOperatorUnsupported},
		},
		{
			Name: "Raw filter of another type is rejected",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				RawFilter:  &common.RawFilter{Type: "soql", Filter: "Email = 'jane@example.com'"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Raw filter must be a string",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				RawFilter:  odataFilter(42),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Contact is found by id",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("fullname"),
				Filter:     equalsFilter("contactid", contactID),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "contactid eq '"+contactID+"'"),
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
			Name: "Field filters are joined by and",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter: common.SearchFilter{
					FieldFilters: []common.FieldFilter{
						{FieldName: "emailaddress1", Operator: common.FilterOperatorEQ, Value: "o'brien@example.com"},
						{FieldName: "statecode", Operator: common.FilterOperatorEQ, Value: 0},
					},
				},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "emailaddress1 eq 'o''brien@example.com' and statecode eq 0"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{"value": [{"contactid": "`+contactID+`"}]}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 1, Done: true},
		},
		{
			Name: "Raw filter is sent as the filter expression",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				RawFilter:  odataFilter("startswith(fullname,'Heri') or mobilephone eq '614-555-0124'"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/contacts"),
					mockcond.QueryParam("$filter", "startswith(fullname,'Heri') or mobilephone eq '614-555-0124'"),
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
				Filter:     equalsFilter("_customerid_value", contactID),
				Limit:      1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/data/v9.2/incidents"),
					mockcond.QueryParam("$filter", "_customerid_value eq '"+contactID+"'"),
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
			Name: "Provider error is returned",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("contactid"),
				Filter:     equalsFilter("emailadress1", "jane@example.com"),
			},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusBadRequest, `{
					"error": {
						"code": "0x80060888",
						"message": "Could not find a property named 'emailadress1' on type 'Microsoft.Dynamics.CRM.contact'."
					}
				}`),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("Could not find a property named 'emailadress1' on type 'Microsoft.Dynamics.CRM.contact'."),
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

func TestEqualityCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   any
		want    string
		wantErr error
	}{
		{name: "string is quoted", value: "614-555-0123", want: "telephone1 eq '614-555-0123'"},
		{name: "quote inside a string is doubled", value: "O'Bryan", want: "telephone1 eq 'O''Bryan'"},
		{name: "GUID is given as a string", value: "{CDCFA450-CB0C-EA11-A813-000D3A1B1223}",
			want: "telephone1 eq '{CDCFA450-CB0C-EA11-A813-000D3A1B1223}'"},
		{name: "boolean is not quoted", value: false, want: "telephone1 eq false"},
		{name: "integer is not quoted", value: 0, want: "telephone1 eq 0"},
		{name: "float has no exponent", value: 15000000.5, want: "telephone1 eq 15000000.5"},
		{name: "time is written in UTC",
			value: time.Date(2026, time.December, 16, 23, 34, 22, 0, time.FixedZone("EET", 2*60*60)),
			want:  "telephone1 eq 2026-12-16T21:34:22Z"},
		{name: "list is not an equality value", value: []string{"a"},
			wantErr: common.ErrSearchFilterValueUnsupported},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := equalityCondition("telephone1", tt.value)
			if tt.wantErr != nil {
				assert.Assert(t, errors.Is(err, tt.wantErr), "got error %v", err)

				return
			}

			assert.NilError(t, err)
			assert.Equal(t, got, tt.want)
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

func odataFilter(filter any) *common.RawFilter {
	return &common.RawFilter{Type: RawFilterTypeOData, Filter: filter}
}
