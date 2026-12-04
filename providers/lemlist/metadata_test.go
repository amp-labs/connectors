package lemlist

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
			Input: []string{"team", "campaigns", "team/senders"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/api/team"),
					Then: mockserver.ResponseString(http.StatusOK, `{"_id": "tea_1", "name": "Sales", "userIds": ["usr_1"]}`),
				}, {
					If:   mockcond.Path("/api/campaigns"),
					Then: mockserver.ResponseString(http.StatusOK, `{"campaigns": [{"_id": "cam_1", "name": "Outbound", "status": "running"}]}`),
				}, {
					If:   mockcond.Path("/api/team/senders"),
					Then: mockserver.ResponseString(http.StatusOK, `[{"userId": "usr_1", "campaigns": []}]`),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"team": {
						DisplayName: "Team",
						Fields: map[string]common.FieldMetadata{
							"_id":     {DisplayName: "_id"},
							"name":    {DisplayName: "name"},
							"userIds": {DisplayName: "userIds"},
						},
					},
					"campaigns": {
						DisplayName: "Campaigns",
						Fields: map[string]common.FieldMetadata{
							"_id":    {DisplayName: "_id"},
							"name":   {DisplayName: "name"},
							"status": {DisplayName: "status"},
						},
					},
					"team/senders": {
						DisplayName: "Team/Senders",
						Fields: map[string]common.FieldMetadata{
							"userId":    {DisplayName: "userId"},
							"campaigns": {DisplayName: "campaigns"},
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
