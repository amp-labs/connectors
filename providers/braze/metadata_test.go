package braze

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
			Input: []string{"campaigns", "custom_attributes"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/campaigns/list"),
					Then: mockserver.ResponseString(http.StatusOK, `{"campaigns": [{"id": "cmp_1", "name": "Welcome", "is_api_campaign": false}]}`),
				}, {
					If:   mockcond.Path("/custom_attributes"),
					Then: mockserver.ResponseString(http.StatusOK, `{"attributes": [{"name": "plan", "data_type": "String"}]}`),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"campaigns": {
						DisplayName: "Campaigns",
						Fields: map[string]common.FieldMetadata{
							"id":              {DisplayName: "id"},
							"name":            {DisplayName: "name"},
							"is_api_campaign": {DisplayName: "is_api_campaign"},
						},
					},
					"custom_attributes": {
						DisplayName: "Custom_attributes",
						Fields: map[string]common.FieldMetadata{
							"name":      {DisplayName: "name"},
							"data_type": {DisplayName: "data_type"},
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
			Workspace:           "test-workspace",
		},
	)
	if err != nil {
		return nil, err
	}

	connector.SetBaseURL(mockutils.ReplaceURLOrigin(connector.HTTPClient().Base, serverURL))

	return connector, nil
}
