package salesforce

import (
	"net/http"
	"strings"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestGetRecordsByIds(t *testing.T) {
	t.Parallel()

	compositeErrorResponse := testutils.DataFromFile(t, "../internal/crm/metadata/test/composite-error-response.json")
	compositeAccountsResponse := testutils.DataFromFile(t, "../internal/crm/metadata/test/composite-list-accounts.json")

	accountIDs := []string{"001ak00000VYVFdAAP", "001ak00000VXkDXAA1"}
	longField := strings.Repeat("x", 2_000)

	isCompositeRequest := mockcond.And{
		mockcond.MethodPOST(),
		mockcond.Path("/services/data/v60.0/composite"),
		mockcond.Or{
			// Account ids can be in different order
			compositeRequestBodyCondition("SELECT Id, " + longField + " FROM Account WHERE Id IN ('" + accountIDs[0] + "','" + accountIDs[1] + "')"),
			compositeRequestBodyCondition("SELECT Id, " + longField + " FROM Account WHERE Id IN ('" + accountIDs[1] + "','" + accountIDs[0] + "')"),
		},
	}

	tests := []testconn.TestCaseGetRecordsByIds{
		{
			Name: "Oversized URL uses composite API and returns subrequest error",
			Input: testconn.ReadByIdsParams{
				ObjectName: "Account",
				RecordIds:  accountIDs,
				Fields:     []string{longField, "Id"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    isCompositeRequest,
				Then:  mockserver.Response(http.StatusOK, compositeErrorResponse),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("HTTP status 400"),
			},
		},
		{
			Name: "Oversized URL uses composite API and parses successful Account rows",
			Input: testconn.ReadByIdsParams{
				ObjectName: "Account",
				RecordIds:  accountIDs,
				Fields:     []string{longField, "Id"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    isCompositeRequest,
				Then:  mockserver.Response(http.StatusOK, compositeAccountsResponse),
			}.Server(),
			Comparator: testconn.ComparatorSortedSubsetReadByIds,
			Expected: []common.ReadResultRow{
				{
					Id:     "001ak00000VXkDXAA1",
					Fields: map[string]any{"id": "001ak00000VXkDXAA1"},
					Raw:    map[string]any{"Id": "001ak00000VXkDXAA1"},
				},
				{
					Id:     "001ak00000VYVFdAAP",
					Fields: map[string]any{"id": "001ak00000VYVFdAAP"},
					Raw:    map[string]any{"Id": "001ak00000VYVFdAAP"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableBatchReader, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}

// responseContactsByIds is a SOQL query response holding two of the requested contacts.
const responseContactsByIds = `{
	"totalSize": 2,
	"done": true,
	"records": [
		{
			"attributes": {"type": "Contact", "url": "/services/data/v60.0/sobjects/Contact/003ak000003dQCGAA2"},
			"Id": "003ak000003dQCGAA2",
			"Name": "Anna Lee"
		},
		{
			"attributes": {"type": "Contact", "url": "/services/data/v60.0/sobjects/Contact/003ak000003dQCDAA2"},
			"Id": "003ak000003dQCDAA2",
			"Name": "Cleo Park"
		}
	]
}`

func contactsByIdsServer(t *testing.T) string {
	t.Helper()

	server := mockserver.Conditional{
		Setup: mockserver.ContentJSON(),
		If:    mockcond.Path("/services/data/v60.0/query"),
		Then:  mockserver.ResponseString(http.StatusOK, responseContactsByIds),
	}.Server()
	t.Cleanup(server.Close)

	return server.URL
}

// Returned ids are not reported as failures.
func TestGetRecordsByIds_NoFailuresWhenEverythingReturned(t *testing.T) {
	t.Parallel()

	conn, err := constructTestConnector(contactsByIdsServer(t))
	if err != nil {
		t.Fatalf("failed to construct test connector: %v", err)
	}

	result, err := conn.GetRecordsByIds(t.Context(), "contact",
		[]string{"003ak000003dQCGAA2", "003ak000003dQCDAA2"}, []string{"Name"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	testconn.RequireRowIds(t, result, "003ak000003dQCGAA2", "003ak000003dQCDAA2")
	testconn.RequireNoFailures(t, result)
}

// Ids the query response leaves out are reported as not-found failures, in requested order.
func TestGetRecordsByIds_ReportsMissingIds(t *testing.T) {
	t.Parallel()

	conn, err := constructTestConnector(contactsByIdsServer(t))
	if err != nil {
		t.Fatalf("failed to construct test connector: %v", err)
	}

	result, err := conn.GetRecordsByIds(t.Context(), "contact",
		[]string{"003ak000003dQXXAA1", "003ak000003dQCGAA2", "003ak000003dQYYAA1", "003ak000003dQCDAA2"},
		[]string{"Name"}, nil)
	if err != nil {
		t.Fatalf("a partial query response must not fail the call: %v", err)
	}

	testconn.RequireRowIds(t, result, "003ak000003dQCGAA2", "003ak000003dQCDAA2")
	testconn.RequireMissingIds(t, result, "003ak000003dQXXAA1", "003ak000003dQYYAA1")
}
