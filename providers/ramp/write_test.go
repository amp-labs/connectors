package ramp

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestWrite(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseErrorUnauthorized := testutils.DataFromFile(t, "errors/unauthorized.json")
	responseErrorBadRequest := testutils.DataFromFile(t, "errors/write-bad-request.json")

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
			Name: "Read-only object is not supported for write",
			Input: common.WriteParams{
				ObjectName: "transactions",
				RecordData: map[string]any{"memo": "lunch"},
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
					mockcond.Path("/developer/v1/departments"),
					mockcond.Body(`{"name":"Engineering"}`),
				},
				Then: mockserver.Response(http.StatusCreated, []byte(`{
					"id": "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
					"name": "Engineering"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
				Data: map[string]any{
					"id":   "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
					"name": "Engineering",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Update department uses PATCH on the record path",
			Input: common.WriteParams{
				ObjectName: "departments",
				RecordId:   "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
				RecordData: map[string]any{"name": "HR"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/developer/v1/departments/d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6"),
					mockcond.Body(`{"name":"HR"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
					"name": "HR"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
				Data: map[string]any{
					"id":   "d1e2f3a4-b5c6-4d7e-8f90-a1b2c3d4e5f6",
					"name": "HR",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Create spend program on hyphenated path",
			Input: common.WriteParams{
				ObjectName: "spend-programs",
				RecordData: map[string]any{
					"display_name": "Software trials",
					"description":  "Monthly budget for software trials",
				},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/developer/v1/spend-programs"),
					mockcond.Body(`{"description":"Monthly budget for software trials","display_name":"Software trials"}`),
				},
				Then: mockserver.Response(http.StatusCreated, []byte(`{
					"id": "f0e1d2c3-b4a5-4968-8776-655443322110",
					"display_name": "Software trials",
					"description": "Monthly budget for software trials"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "f0e1d2c3-b4a5-4968-8776-655443322110",
				Data: map[string]any{
					"id":           "f0e1d2c3-b4a5-4968-8776-655443322110",
					"display_name": "Software trials",
					"description":  "Monthly budget for software trials",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Creating a user is not supported",
			Input: common.WriteParams{
				ObjectName: "users",
				RecordData: map[string]any{"email": "ada@example.com", "first_name": "Ada"},
			},
			Server: mockserver.Dummy(),
			ExpectedErrs: []error{
				common.ErrOperationNotSupportedForObject,
				testutils.StringError("users can only be updated, not created"),
			},
		},
		{
			// Ramp answers a user update with an empty JSON object.
			Name: "Update user",
			Input: common.WriteParams{
				ObjectName: "users",
				RecordId:   "5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d",
				RecordData: map[string]any{"role": "BUSINESS_ADMIN"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/developer/v1/users/5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d"),
					mockcond.Body(`{"role":"BUSINESS_ADMIN"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{}`)),
			}.Server(),
			Expected:     &common.WriteResult{Success: true},
			ExpectedErrs: nil,
		},
		{
			// cards stays readable for existing integrations, but its write endpoint was removed by Ramp.
			Name: "Legacy cards object is not supported for write",
			Input: common.WriteParams{
				ObjectName: "cards",
				RecordId:   "c9d8e7f6-a5b4-4c3d-9e2f-1a0b9c8d7e6f",
				RecordData: map[string]any{"display_name": "WFH Spending Card"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			// Ramp takes receipts as a multipart/form-data upload, which the JSON writer cannot send.
			Name: "Receipts are not supported for write",
			Input: common.WriteParams{
				ObjectName: "receipts",
				RecordData: map[string]any{"transaction_id": "0b2bce4e-28f9-4d3c-8d3b-3c46d2d32e11"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Create physical card",
			Input: common.WriteParams{
				ObjectName: "cards/physical",
				RecordData: map[string]any{
					"user_id": "5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d",
					"shipping_address": map[string]any{
						"address1":    "123 Main St",
						"city":        "New York City",
						"country":     "US",
						"first_name":  "Ada",
						"last_name":   "Lovelace",
						"postal_code": "10003",
						"state":       "NY",
					},
				},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/developer/v1/cards/physical"),
					mockcond.Body(`{"shipping_address":{"address1":"123 Main St","city":"New York City","country":"US",` +
						`"first_name":"Ada","last_name":"Lovelace","postal_code":"10003","state":"NY"},` +
						`"user_id":"5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
					"cardholder_id": "5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d",
					"is_physical": true,
					"state": "UNACTIVATED"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
				Data: map[string]any{
					"id":            "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
					"cardholder_id": "5b6f1d1c-2c0b-4d8b-9b8a-9a3f6f0b1c2d",
					"is_physical":   true,
					"state":         "UNACTIVATED",
				},
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Update physical card",
			Input: common.WriteParams{
				ObjectName: "cards/physical",
				RecordId:   "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
				RecordData: map[string]any{"display_name": "WFH Spending Card"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/developer/v1/cards/physical/b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e"),
					mockcond.Body(`{"display_name":"WFH Spending Card"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{
					"id": "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
					"display_name": "WFH Spending Card"
				}`)),
			}.Server(),
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
				Data: map[string]any{
					"id":           "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e",
					"display_name": "WFH Spending Card",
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
				Always: mockserver.Response(http.StatusUnauthorized, responseErrorUnauthorized),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrAccessToken,
				testutils.StringError("Invalid or expired access token"),
			},
		},
		{
			Name: "Bad request error",
			Input: common.WriteParams{
				ObjectName: "departments",
				RecordData: map[string]any{"display_name": "Engineering"},
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseErrorBadRequest),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrCaller,
				testutils.StringError("Missing data for required field: name"),
			},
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
