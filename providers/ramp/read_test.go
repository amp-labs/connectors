package ramp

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

	responseTransactions := testutils.DataFromFile(t, "read/transactions/response.json")
	responseFunds := testutils.DataFromFile(t, "read/funds/response.json")
	responseCards := testutils.DataFromFile(t, "read/cards/response.json")
	responseUnifiedRequests := testutils.DataFromFile(t, "read/unified-requests/response.json")
	responseTripsNested := testutils.DataFromFile(t, "read/trips/nested.json")
	responseTripsFlat := testutils.DataFromFile(t, "read/trips/flat.json")
	responseCreditsNested := testutils.DataFromFile(t, "read/vendor-credits/nested.json")
	responseCreditsFlat := testutils.DataFromFile(t, "read/vendor-credits/flat.json")
	responseEmpty := testutils.DataFromFile(t, "read/empty-response.json")
	responseErrorUnauthorized := testutils.DataFromFile(t, "errors/unauthorized.json")
	responseErrorBadRequest := testutils.DataFromFile(t, "errors/bad-request.json")
	responseErrorRateLimited := testutils.DataFromFile(t, "errors/rate-limited.json")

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
			Input:        common.ReadParams{ObjectName: "transactions"},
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
			Name: "Read transactions first page returns next page URL",
			Input: common.ReadParams{
				ObjectName: "transactions",
				Fields:     connectors.Fields("id", "amount", "merchant_name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/developer/v1/transactions"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseTransactions),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":            "0b2bce4e-28f9-4d3c-8d3b-3c46d2d32e11",
						"amount":        42.5,
						"merchant_name": "Blue Bottle Coffee",
					},
					Raw: map[string]any{
						"id":            "0b2bce4e-28f9-4d3c-8d3b-3c46d2d32e11",
						"state":         "CLEARED",
						"currency_code": "USD",
						"card_holder": map[string]any{
							"user_id":    "5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d",
							"first_name": "Ada",
							"last_name":  "Lovelace",
						},
					},
				}, {
					Fields: map[string]any{
						"id":            "7c1e9f6a-5d2b-4e0f-a3c4-8b7d6e5f4a3b",
						"amount":        float64(1200),
						"merchant_name": "Amazon Web Services",
					},
					Raw: map[string]any{
						"id":    "7c1e9f6a-5d2b-4e0f-a3c4-8b7d6e5f4a3b",
						"state": "PENDING",
					},
				}},
				NextPage: "https://api.ramp.com/developer/v1/transactions?page_size=100&start=7c1e9f6a-5d2b-4e0f-a3c4-8b7d6e5f4a3b", //nolint:lll
				Done:     false,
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
				If: mockcond.And{
					mockcond.Path("/developer/v1/departments"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: &common.ReadResult{
				Rows:     0,
				Data:     []common.ReadResultRow{},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of transactions uses from_date",
			Input: common.ReadParams{
				ObjectName: "transactions",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/transactions"),
					mockcond.QueryParam("from_date", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of reimbursements uses updated_after",
			Input: common.ReadParams{
				ObjectName: "reimbursements",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/reimbursements"),
					mockcond.QueryParam("updated_after", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Read last page of funds returns done",
			Input: common.ReadParams{
				ObjectName: "funds",
				Fields:     connectors.Fields("id", "display_name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/developer/v1/funds"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseFunds),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":           "a3f1c2d4-6b7e-4f80-9a1b-2c3d4e5f6a7b",
						"display_name": "Team offsite",
					},
					Raw: map[string]any{
						"id":           "a3f1c2d4-6b7e-4f80-9a1b-2c3d4e5f6a7b",
						"state":        "ACTIVE",
						"is_shareable": true,
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of funds uses created_after",
			Input: common.ReadParams{
				ObjectName: "funds",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/funds"),
					mockcond.QueryParam("created_after", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of vendor credits uses from_created_at",
			Input: common.ReadParams{
				ObjectName: "vendors/credits",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/vendors/credits"),
					mockcond.QueryParam("from_created_at", "2026-11-01T08:30:00Z"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Read of object without incremental support ignores Since",
			Input: common.ReadParams{
				ObjectName: "departments",
				Fields:     connectors.Fields("id"),
				Since:      since,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/departments"),
					mockcond.QueryParam("page_size", "100"),
					mockcond.QueryParamsMissing("from_date", "updated_after", "from_created_at"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			// cards is no longer in Ramp's published OpenAPI spec but is kept for existing integrations.
			Name: "Read last page of legacy cards object returns done",
			Input: common.ReadParams{
				ObjectName: "cards",
				Fields:     connectors.Fields("id", "last_four"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/cards"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseCards),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":        "c9d8e7f6-a5b4-4c3d-9e2f-1a0b9c8d7e6f",
						"last_four": "4242",
					},
					Raw: map[string]any{
						"id":          "c9d8e7f6-a5b4-4c3d-9e2f-1a0b9c8d7e6f",
						"is_physical": false,
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			// Ramp's spec documents unified-requests as a top-level array rather than a data envelope.
			Name: "Read unified requests returned as a top-level array",
			Input: common.ReadParams{
				ObjectName: "unified-requests",
				Fields:     connectors.Fields("id", "display_request_number"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/unified-requests"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseUnifiedRequests),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":                     "e4d3c2b1-a098-4f76-8e5d-4c3b2a190807",
						"display_request_number": "REQ-1042",
					},
					Raw: map[string]any{
						"created_at": "2026-11-02T09:15:00+00:00",
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			// Ramp's spec declares "data" as an array of arrays for trips and vendor credits,
			// while the examples in the same spec show a flat array. Both shapes are supported.
			Name: "Read trips from nested data arrays",
			Input: common.ReadParams{
				ObjectName: "trips",
				Fields:     connectors.Fields("id", "name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/trips"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseTripsNested),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Id:     "1f2e3d4c-5b6a-4798-8a9b-0c1d2e3f4a5b",
					Fields: map[string]any{"id": "1f2e3d4c-5b6a-4798-8a9b-0c1d2e3f4a5b", "name": "NYC onsite"},
					Raw:    map[string]any{"status": "completed"},
				}, {
					Id:     "2a3b4c5d-6e7f-4809-9bac-1d2e3f4a5b6c",
					Fields: map[string]any{"id": "2a3b4c5d-6e7f-4809-9bac-1d2e3f4a5b6c", "name": "Berlin conference"},
					Raw:    map[string]any{"status": "completed"},
				}},
				NextPage: "https://api.ramp.com/developer/v1/trips?page_size=100&start=2a3b4c5d-6e7f-4809-9bac-1d2e3f4a5b6c", //nolint:lll
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read trips from a flat data array",
			Input: common.ReadParams{
				ObjectName: "trips",
				Fields:     connectors.Fields("id", "name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/trips"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseTripsFlat),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "1f2e3d4c-5b6a-4798-8a9b-0c1d2e3f4a5b",
					Fields: map[string]any{"id": "1f2e3d4c-5b6a-4798-8a9b-0c1d2e3f4a5b", "name": "NYC onsite"},
					Raw:    map[string]any{"status": "completed"},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read vendor credits from nested data arrays",
			Input: common.ReadParams{
				ObjectName: "vendors/credits",
				Fields:     connectors.Fields("id", "vendor_id"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/vendors/credits"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseCreditsNested),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "a1b2c3d4-e5f6-7890-1234-567890abcdef",
					Fields: map[string]any{"id": "a1b2c3d4-e5f6-7890-1234-567890abcdef", "vendor_id": "f1e2d3c4-b5a6-7890-1234-567890fedcba"},
					Raw:    map[string]any{"reference_number": "VENDORCREDITREF_12345"},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read vendor credits from a flat data array",
			Input: common.ReadParams{
				ObjectName: "vendors/credits",
				Fields:     connectors.Fields("id", "vendor_id"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/developer/v1/vendors/credits"),
					mockcond.QueryParam("page_size", "100"),
				},
				Then: mockserver.Response(http.StatusOK, responseCreditsFlat),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "a1b2c3d4-e5f6-7890-1234-567890abcdef",
					Fields: map[string]any{"id": "a1b2c3d4-e5f6-7890-1234-567890abcdef", "vendor_id": "f1e2d3c4-b5a6-7890-1234-567890fedcba"},
					Raw:    map[string]any{"reference_number": "VENDORCREDITREF_12345"},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Unauthorized error",
			Input: common.ReadParams{
				ObjectName: "transactions",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusUnauthorized, responseErrorUnauthorized),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrAccessToken,
				testutils.StringError("Invalid or expired access token"),
			},
		},
		{
			Name: "Bad request error",
			Input: common.ReadParams{
				ObjectName: "transactions",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseErrorBadRequest),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrCaller,
				testutils.StringError("Invalid value for page_size"),
			},
		},
		{
			// common.InterpretError treats 429 as retryable; the platform owns backoff and
			// reads Retry-After from the HTTP error's headers.
			Name: "Rate limited error is retryable",
			Input: common.ReadParams{
				ObjectName: "transactions",
				Fields:     connectors.Fields("id"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusTooManyRequests, responseErrorRateLimited),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrRetryable,
				testutils.StringError("Rate limit exceeded"),
			},
		},
		{
			Name: "Internal server error",
			Input: common.ReadParams{
				ObjectName: "transactions",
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
				return constructTestConnector(tt.Server)
			})
		})
	}
}
