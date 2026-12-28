package brex

import (
	"net/http"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestRead(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseUsersFirstPage := testutils.DataFromFile(t, "read/users/first-page.json")
	responseUsersLastPage := testutils.DataFromFile(t, "read/users/last-page.json")
	responseCardAccounts := testutils.DataFromFile(t, "read/accounts-card/response.json")
	responseFields := testutils.DataFromFile(t, "read/fields/first-page.json")
	responseEmpty := testutils.DataFromFile(t, "read/empty-response.json")

	since := time.Date(2026, 11, 1, 8, 30, 0, 0, time.UTC)

	tests := []testconn.TestCaseRead{
		{
			Name:         "Read object must be included",
			Input:        common.ReadParams{},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.ReadParams{ObjectName: "users"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:         "Unknown object is not supported",
			Input:        common.ReadParams{ObjectName: "butterflies", Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Read users first page returns the next page URL",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id", "email"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/v2/users"),
					mockcond.QueryParam("limit", "1000"),
					mockcond.QueryParamsMissing("cursor"),
				},
				Then: mockserver.Response(http.StatusOK, responseUsersFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
						"email": "ada@example.com",
					},
					Raw: map[string]any{
						"first_name":    "Ada",
						"status":        "ACTIVE",
						"department_id": "cudept_cl1a2b3c4d5e6f7g8h9i0j1k",
					},
				}, {
					Fields: map[string]any{
						"id":    "cuuser_cl9z8y7x6w5v4u3t2s1r0q9p",
						"email": "grace@example.com",
					},
					Raw: map[string]any{
						"status":     "INVITED",
						"manager_id": "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/users?cursor=dXNlcl8wMDI%3D&limit=1000",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read users next page requests the URL as is and is done",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
				NextPage:   testconn.URLTestServer + "/v2/users?cursor=dXNlcl8wMDI%3D&limit=1000",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/users"),
					mockcond.QueryParam("limit", "1000"),
					mockcond.QueryParam("cursor", "dXNlcl8wMDI="),
				},
				Then: mockserver.Response(http.StatusOK, responseUsersLastPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": "cuuser_cl5m6n7o8p9q0r1s2t3u4v5w"},
					Raw:    map[string]any{"email": "alan@example.com"},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read card accounts from a top-level array without pagination params",
			Input: common.ReadParams{
				ObjectName: "accounts/card",
				Fields:     connectors.Fields("id", "status"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/accounts/card"),
					mockcond.QueryParamsMissing("limit", "cursor"),
				},
				Then: mockserver.Response(http.StatusOK, responseCardAccounts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":     "dpacc_cl2b3c4d5e6f7g8h9i0j1k2l",
						"status": "ACTIVE",
					},
					Raw: map[string]any{
						"current_balance": map[string]any{"amount": float64(125000), "currency": "USD"},
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read empty result",
			Input: common.ReadParams{
				ObjectName: "departments",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/departments"),
				Then:  mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of expenses uses updated_at_start and the smaller page size",
			Input: common.ReadParams{
				ObjectName: "expenses",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v1/expenses"),
					mockcond.QueryParam("limit", "100"),
					mockcond.QueryParam("updated_at_start", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of trips uses last_updated_after",
			Input: common.ReadParams{
				ObjectName: "trips",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v1/trips"),
					mockcond.QueryParam("last_updated_after", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of card transactions uses posted_at_start",
			Input: common.ReadParams{
				ObjectName: "transactions/card/primary",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/transactions/card/primary"),
					mockcond.QueryParam("posted_at_start", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of fields filters by updated_at and continues to the next page",
			Input: common.ReadParams{
				ObjectName: "fields",
				Fields:     connectors.Fields("name"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v1/fields"),
					mockcond.QueryParam("limit", "1000"),
				},
				Then: mockserver.Response(http.StatusOK, responseFields),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			// The outdated record comes between two recent ones, so it must not stop the read.
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"name": "Project"},
					Raw:    map[string]any{"updated_at": "2026-11-01T08:30:00Z"},
				}, {
					Fields: map[string]any{"name": "Client"},
					Raw:    map[string]any{"updated_at": "2026-11-05T12:00:00.250Z"},
				}},
				NextPage: testconn.URLTestServer + "/v1/fields?cursor=ZmllbGRfMDAz&limit=1000",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Full read of fields returns every record",
			Input: common.ReadParams{
				ObjectName: "fields",
				Fields:     connectors.Fields("name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v1/fields"),
				Then:  mockserver.Response(http.StatusOK, responseFields),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     3,
				NextPage: testconn.URLTestServer + "/v1/fields?cursor=ZmllbGRfMDAz&limit=1000",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read of object without incremental support ignores Since",
			Input: common.ReadParams{
				ObjectName: "vendors",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v1/vendors"),
					mockcond.QueryParamsMissing("updated_at_start", "last_updated_after", "posted_at_start"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Unauthorized error",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusUnauthorized, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrAccessToken},
		},
		{
			Name: "Forbidden error for a missing scope",
			Input: common.ReadParams{
				ObjectName: "cards",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusForbidden, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrForbidden},
		},
		{
			// common.InterpretError treats 429 as retryable; the platform owns backoff and
			// reads Retry-After from the HTTP error's headers.
			Name: "Rate limited error is retryable",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusTooManyRequests, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrRetryable},
		},
		{
			Name: "Internal server error",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusInternalServerError, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrServer},
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
