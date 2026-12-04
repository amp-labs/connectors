package gitlab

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
			Input: []string{"audit_events", "application/appearance"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/api/v4/audit_events"),
					Then: mockserver.ResponseString(http.StatusOK, `[{"id": 1, "author_id": 2, "entity_type": "Project"}]`),
				}, {
					If:   mockcond.Path("/api/v4/application/appearance"),
					Then: mockserver.ResponseString(http.StatusOK, `{"title": "GitLab", "description": "Welcome"}`),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"audit_events": {
						DisplayName: "Audit_events",
						Fields: map[string]common.FieldMetadata{
							"id":          {DisplayName: "id"},
							"author_id":   {DisplayName: "author_id"},
							"entity_type": {DisplayName: "entity_type"},
						},
					},
					"application/appearance": {
						DisplayName: "Application/Appearance",
						Fields: map[string]common.FieldMetadata{
							"title":       {DisplayName: "title"},
							"description": {DisplayName: "description"},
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
