package monday

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestListObjectMetadata(t *testing.T) { // nolint:funlen,gocognit,cyclop
	t.Parallel()

	usersIntrospectionRequest := testutils.DataFromFile(t, "metadata/users-introspection-request.json")
	usersIntrospectionResponse := testutils.DataFromFile(t, "metadata/users-introspection-response.json")

	tests := []testconn.TestCaseListObjectMetadata{
		{
			Name:  "Successfully describe object with metadata",
			Input: []string{"users"},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/v2"),
					mockcond.BodyBytes(usersIntrospectionRequest),
				},
				Then: mockserver.Response(http.StatusOK, usersIntrospectionResponse),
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
