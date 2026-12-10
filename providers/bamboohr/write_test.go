package bamboohr

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestWrite(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseProjectCreate := testutils.DataFromFile(t, "write/time-tracking-project-create.json")
	responseTimeOffCreate := testutils.DataFromFile(t, "write/time-off-request-create.json")
	responseOrgLocationUpdate := testutils.DataFromFile(t, "write/hris-org-location-update.json")
	responseEmployeeUpdate := testutils.DataFromFile(t, "write/employee-update.json")

	tests := []testconn.TestCaseWrite{
		{
			Name:         "Write object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name: "Unsupported object is rejected",
			Input: common.WriteParams{
				ObjectName: "calendar-events",
				RecordData: map[string]any{"name": "All Hands"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Create time tracking project",
			Input: common.WriteParams{
				ObjectName: "time-tracking/projects",
				RecordData: map[string]any{"name": "Client Work", "billable": true},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/api/v1/time-tracking/projects"),
				},
				Then: mockserver.Response(http.StatusCreated, responseProjectCreate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "42",
				Data:     map[string]any{"id": float64(42), "name": "Client Work"},
			},
		},
		{
			Name: "Update time tracking project",
			Input: common.WriteParams{
				ObjectName: "time-tracking/projects",
				RecordId:   "42",
				RecordData: map[string]any{"name": "Client Work Renamed"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/api/v1/time-tracking/projects/42"),
				},
				Then: mockserver.Response(http.StatusOK, responseProjectCreate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "42",
				Data:     map[string]any{"id": float64(42), "name": "Client Work"},
			},
		},
		{
			Name: "Create time off request",
			Input: common.WriteParams{
				ObjectName: "time-off/requests",
				RecordData: map[string]any{
					"employeeId": 123,
					"startDate":  "2026-06-01",
					"endDate":    "2026-06-03",
				},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/api/v1/time-off/requests"),
				},
				Then: mockserver.Response(http.StatusCreated, responseTimeOffCreate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "601",
				Data:     map[string]any{"id": float64(601), "employeeId": float64(123)},
			},
		},
		{
			Name: "Update time off request",
			Input: common.WriteParams{
				ObjectName: "time-off/requests",
				RecordId:   "601",
				RecordData: map[string]any{"employeeNote": "Updated note"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/api/v1/time-off/requests/601"),
				},
				Then: mockserver.Response(http.StatusOK, responseTimeOffCreate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "601",
				Data:     map[string]any{"id": float64(601)},
			},
		},
		{
			Name: "Update org location",
			Input: common.WriteParams{
				ObjectName: "hris/org/locations",
				RecordId:   "9",
				RecordData: map[string]any{"label": "HQ"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPUT(),
					mockcond.Path("/api/v1/hris/org/locations/9"),
				},
				Then: mockserver.Response(http.StatusOK, responseOrgLocationUpdate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "9",
				Data:     map[string]any{"id": "9", "label": "HQ"},
			},
		},
		{
			Name: "Update holiday",
			Input: common.WriteParams{
				ObjectName: "holidays",
				RecordId:   "12",
				RecordData: map[string]any{"name": "Company Day"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPATCH(),
					mockcond.Path("/api/v1/holidays/12"),
				},
				Then: mockserver.Response(http.StatusOK, responseProjectCreate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "42",
				Data:     map[string]any{"id": float64(42), "name": "Client Work"},
			},
		},
		{
			Name: "Update employee uses POST",
			Input: common.WriteParams{
				ObjectName: "employees",
				RecordId:   "15",
				RecordData: map[string]any{"firstName": "Ava"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/api/v1/employees/15"),
				},
				Then: mockserver.Response(http.StatusOK, responseEmployeeUpdate),
			}.Server(),
			Comparator: testconn.ComparatorSubsetWrite,
			Expected: &common.WriteResult{
				Success:  true,
				RecordId: "15",
				Data:     map[string]any{"id": "15", "firstName": "Ava"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableWriter, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
