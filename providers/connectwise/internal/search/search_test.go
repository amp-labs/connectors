package search

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/connectwise/internal/core"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestSearch(t *testing.T) { // nolint:funlen,cyclop
	t.Parallel()

	responseContacts := testutils.DataFromFile(t, "contact-jorge-smith.json")

	tests := []testconn.TestCaseSearch{
		{
			Name:         "Object name must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one search filter is requested",
			Input:        common.SearchParams{ObjectName: "contacts", Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Searching contacts by equality condition",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("AMPERSAND-defaultPhone", "AMPERSAND-defaultPhoneId", "firstName"),
				Filter:     connectors.SearchFilter{}.FilterBy("firstName", "eq", "Jorge"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v4_6_release/apis/3.0/company/contacts"),
					mockcond.QueryParam("conditions", `firstName = "Jorge"`),
					mockcond.QueryParam("pageSize", "1000"),
				},
				Then: mockserver.Response(http.StatusOK, responseContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id: "1",
					Fields: map[string]any{
						"ampersand-defaultphone":   "+13344455",
						"ampersand-defaultphoneid": "22",
						"firstname":                "Jorge",
					},
					Raw: map[string]any{"lastName": "Smith"}},
				},
				NextPage: "",
				Done:     true,
			},
		},
		{
			Name: "Searching contacts by inclusion condition",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("AMPERSAND-defaultPhone"),
				Filter:     connectors.SearchFilter{}.FilterBy("id", "in", []string{"1", "2", "3"}),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v4_6_release/apis/3.0/company/contacts"),
					mockcond.QueryParam("conditions", `id in (1,2,3)`),
					mockcond.QueryParam("pageSize", "1000"),
				},
				Then: mockserver.Response(http.StatusOK, responseContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "1",
					Fields: map[string]any{"ampersand-defaultphone": "+13344455"},
					Raw:    map[string]any{"lastName": "Smith"}},
				},
				NextPage: "",
				Done:     true,
			},
		},
		{
			Name: "Searching contacts by first name inclusion condition",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("firstName"),
				Filter:     connectors.SearchFilter{}.FilterBy("firstName", "in", []string{"Jorge", "Sam"}),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v4_6_release/apis/3.0/company/contacts"),
					mockcond.QueryParam("conditions", `firstName in (Jorge,Sam)`),
					mockcond.QueryParam("pageSize", "1000"),
				},
				Then: mockserver.Response(http.StatusOK, responseContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "1",
					Fields: map[string]any{"firstname": "Jorge"},
					Raw:    map[string]any{"lastName": "Smith"},
				}},
				NextPage: "",
				Done:     true,
			},
		},
		{
			Name: "Searching contacts by raw filter",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("firstName"),
				RawFilter:  &common.RawFilter{Type: "conditions", Filter: `firstName = "Jorge"`},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v4_6_release/apis/3.0/company/contacts"),
					mockcond.QueryParam("conditions", `firstName = "Jorge"`),
					mockcond.QueryParam("pageSize", "1000"),
				},
				Then: mockserver.Response(http.StatusOK, responseContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "1",
					Fields: map[string]any{"firstname": "Jorge"},
					Raw:    map[string]any{"lastName": "Smith"},
				}},
				NextPage: "",
				Done:     true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestStrategy(tt.Server)
			})
		})
	}
}

func TestGetConditionsQueryParam(t *testing.T) { // nolint:funlen
	t.Parallel()

	tests := []struct {
		name    string
		params  common.SearchParams
		want    string
		wantErr error
	}{
		{
			name: "raw condition",
			params: common.SearchParams{
				RawFilter: &common.RawFilter{Type: RawTypeFilterConditions, Filter: `firstName = "Jorge"`},
			},
			want: `firstName = "Jorge"`,
		},
		{
			name: "raw condition takes precedence over field filters",
			params: common.SearchParams{
				RawFilter: &common.RawFilter{Type: RawTypeFilterConditions, Filter: `lastName = "Smith"`},
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "firstName",
					Operator:  common.FilterOperatorEQ,
					Value:     "Jorge",
				}}},
			},
			want: `lastName = "Smith"`,
		},
		{
			name: "equality condition",
			params: common.SearchParams{
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "firstName",
					Operator:  common.FilterOperatorEQ,
					Value:     "Jorge",
				}}},
			},
			want: `firstName = "Jorge"`,
		},
		{
			name: "inclusion condition",
			params: common.SearchParams{
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "firstName",
					Operator:  common.FilterOperatorIn,
					Value:     []string{"Jorge", "Fred"},
				}}},
			},
			want: `firstName in (Jorge,Fred)`,
		},
		{
			name: "multiple conditions are joined with and",
			params: common.SearchParams{
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{
					{FieldName: "firstName", Operator: common.FilterOperatorEQ, Value: "Jorge"},
					{FieldName: "lastName", Operator: common.FilterOperatorEQ, Value: "Smith"},
				}},
			},
			want: `firstName = "Jorge" and lastName = "Smith"`,
		},
		{
			name: "no conditions",
		},
		{
			name: "unsupported operator",
			params: common.SearchParams{
				Filter: common.SearchFilter{FieldFilters: []common.FieldFilter{{
					FieldName: "firstName",
					Operator:  "gt",
					Value:     "Jorge",
				}}},
			},
			wantErr: common.ErrSearchFilterOperatorUnsupported,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := getConditionsQueryParam(&tt.params)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("getConditionsQueryParam() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("getConditionsQueryParam() = %q, want %q", got, tt.want)
			}
		})
	}
}

func constructTestStrategy(server *httptest.Server) (*Strategy, error) {
	base, err := core.NewBase(common.ConnectorParams{
		AuthenticatedClient: server.Client(),
		Metadata:            map[string]string{"clientId": "test-client-id"},
	})
	if err != nil {
		return nil, err
	}

	base.SetUnitTestMockServerBaseUrl(server.URL)

	return NewStrategy(base), nil
}
