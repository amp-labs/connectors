package mixmax

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
)

func TestListObjectMetadata(t *testing.T) { // nolint:funlen,gocognit,cyclop
	t.Parallel()

	tests := []testconn.TestCaseListObjectMetadata{
		{
			Name:  "Successfully describe objects with metadata",
			Input: []string{"users/me", "codesnippets"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/v1/users/me"),
					Then: mockserver.ResponseString(http.StatusOK, `{"_id": "usr_1", "email": "jane@example.com"}`),
				}, {
					If:   mockcond.Path("/v1/codesnippets"),
					Then: mockserver.ResponseString(http.StatusOK, `{"results": [{"_id": "cs_1", "title": "Greeting", "html": "<p>Hi</p>"}]}`),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"users/me": {
						DisplayName: "Users/Me",
						Fields: map[string]common.FieldMetadata{
							"_id":   {DisplayName: "_id"},
							"email": {DisplayName: "email"},
						},
					},
					"codesnippets": {
						DisplayName: "Codesnippets",
						Fields: map[string]common.FieldMetadata{
							"_id":   {DisplayName: "_id"},
							"title": {DisplayName: "title"},
							"html":  {DisplayName: "html"},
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

func constructTestConnector(serverURL string) (*Connector, error) {
	connector, err := NewConnector(
		common.ConnectorParams{
			AuthenticatedClient: mockutils.NewClient(),
		},
	)
	if err != nil {
		return nil, err
	}

	connector.SetBaseURL(mockutils.ReplaceURLOrigin(connector.HTTPClient().Base, serverURL))

	return connector, nil
}
