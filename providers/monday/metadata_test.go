package monday

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
)

func TestListObjectMetadata(t *testing.T) { // nolint:funlen,gocognit,cyclop
	t.Parallel()

	userTypeResponse := `{"data": {"__type": {"name": "User", "fields": [
		{"name": "id", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "ID"}}},
		{"name": "name", "type": {"name": "String", "kind": "SCALAR", "ofType": null}},
		{"name": "email", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String"}}}
	]}}}`

	tests := []testconn.TestCaseListObjectMetadata{
		{
			Name:  "Successfully describe object with metadata",
			Input: []string{"users"},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.And{mockcond.MethodPOST(), mockcond.Path("/v2")},
				Then:  mockserver.ResponseString(http.StatusOK, userTypeResponse),
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"users": {
						DisplayName: "Users",
						Fields: map[string]common.FieldMetadata{
							"id":    {DisplayName: "id"},
							"name":  {DisplayName: "name"},
							"email": {DisplayName: "email"},
						},
					},
				},
				Errors: nil,
			},
			ExpectedErrs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableMetadataReader, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
