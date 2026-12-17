package brex

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
	"github.com/google/uuid"
)

// hasIdempotencyKey checks that the request carries a UUID Idempotency-Key header.
var hasIdempotencyKey = mockcond.Check(func(w http.ResponseWriter, r *http.Request) bool { //nolint:gochecknoglobals
	return uuid.Validate(r.Header.Get("Idempotency-Key")) == nil
})

func TestWrite(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	tests := []testconn.TestCaseWrite{
		{
			Name:         "Write object must be included",
			Input:        common.WriteParams{},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "Write needs data payload",
			Input:        common.WriteParams{ObjectName: "departments"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingRecordData},
		},
		{
			Name: "Transfers are not supported for write",
			Input: common.WriteParams{
				ObjectName: "transfers",
				RecordData: map[string]any{"description": "Payout"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Create department",
			Input: common.WriteParams{
				ObjectName: "departments",
				RecordData: map[string]any{"name": "Engineering"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/v2/departments"),
					mockcond.Body(`{"name":"Engineering"}`),
					hasIdempotencyKey,
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "cudept_cl1a2b3c4d5e6f7g8h9i0j1k",
					"name": "Engineering",
					"description": null
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "cudept_cl1a2b3c4d5e6f7g8h9i0j1k",
				Data: map[string]any{
					"id":          "cudept_cl1a2b3c4d5e6f7g8h9i0j1k",
					"name":        "Engineering",
					"description": nil,
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Update user uses PUT on the record path",
			Input: common.WriteParams{
				ObjectName: "users",
				RecordId:   "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
				RecordData: map[string]any{"department_id": "cudept_cl1a2b3c4d5e6f7g8h9i0j1k"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPUT(),
					mockcond.Path("/v2/users/cuuser_cl0a1b2c3d4e5f6g7h8i9j0k"),
					mockcond.Body(`{"department_id":"cudept_cl1a2b3c4d5e6f7g8h9i0j1k"}`),
					hasIdempotencyKey,
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
					"email": "ada@example.com",
					"department_id": "cudept_cl1a2b3c4d5e6f7g8h9i0j1k"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
				Data: map[string]any{
					"id":            "cuuser_cl0a1b2c3d4e5f6g7h8i9j0k",
					"email":         "ada@example.com",
					"department_id": "cudept_cl1a2b3c4d5e6f7g8h9i0j1k",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Create vendor on the v1 path",
			Input: common.WriteParams{
				ObjectName: "vendors",
				RecordData: map[string]any{"company_name": "Acme Supplies"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/v1/vendors"),
					mockcond.Body(`{"company_name":"Acme Supplies"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "vendor_cl3c4d5e6f7g8h9i0j1k2l3m",
					"company_name": "Acme Supplies"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "vendor_cl3c4d5e6f7g8h9i0j1k2l3m",
				Data: map[string]any{
					"id":           "vendor_cl3c4d5e6f7g8h9i0j1k2l3m",
					"company_name": "Acme Supplies",
				},
			},
			ExpectedErrs: nil,
		},
		{
			// Budgets return their ID as budget_id rather than id.
			Name: "Update budget reads the record ID from budget_id",
			Input: common.WriteParams{
				ObjectName: "budgets",
				RecordId:   "budget_cl4d5e6f7g8h9i0j1k2l3m4n",
				RecordData: map[string]any{"description": "Q1 offsite"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPUT(),
					mockcond.Path("/v2/budgets/budget_cl4d5e6f7g8h9i0j1k2l3m4n"),
					mockcond.Body(`{"description":"Q1 offsite"}`),
					hasIdempotencyKey,
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"budget_id": "budget_cl4d5e6f7g8h9i0j1k2l3m4n",
					"name": "Offsite",
					"description": "Q1 offsite"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "budget_cl4d5e6f7g8h9i0j1k2l3m4n",
				Data: map[string]any{
					"budget_id":   "budget_cl4d5e6f7g8h9i0j1k2l3m4n",
					"name":        "Offsite",
					"description": "Q1 offsite",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Creating a card expense is not supported",
			Input: common.WriteParams{
				ObjectName: "expenses/card",
				RecordData: map[string]any{"memo": "Team lunch"},
			},
			Server: mockserver.Dummy(),
			ExpectedErrs: []error{
				common.ErrOperationNotSupportedForObject,
				testutils.StringError("expenses/card can only be updated, not created"),
			},
		},
		{
			Name: "Update card expense memo",
			Input: common.WriteParams{
				ObjectName: "expenses/card",
				RecordId:   "expense_cl5e6f7g8h9i0j1k2l3m4n5o",
				RecordData: map[string]any{"memo": "Team lunch"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPUT(),
					mockcond.Path("/v1/expenses/card/expense_cl5e6f7g8h9i0j1k2l3m4n5o"),
					mockcond.Body(`{"memo":"Team lunch"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "expense_cl5e6f7g8h9i0j1k2l3m4n5o",
					"memo": "Team lunch"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "expense_cl5e6f7g8h9i0j1k2l3m4n5o",
				Data: map[string]any{
					"id":   "expense_cl5e6f7g8h9i0j1k2l3m4n5o",
					"memo": "Team lunch",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Unauthorized error",
			Input: common.WriteParams{
				ObjectName: "departments",
				RecordData: map[string]any{"name": "Engineering"},
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusUnauthorized, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrAccessToken},
		},
		{
			Name: "Bad request error",
			Input: common.WriteParams{
				ObjectName: "departments",
				RecordData: map[string]any{"description": "Missing name"},
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, []byte(`{}`)),
			}.Server(),
			ExpectedErrs: []error{common.ErrCaller},
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableWriter, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
