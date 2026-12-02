package groove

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
			Input: []string{"tickets", "tickets/count"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/v1/tickets"),
					Then: mockserver.ResponseString(http.StatusOK, `{"tickets": [{"number": 1, "title": "Help", "state": "opened"}]}`),
				}, {
					If:   mockcond.Path("/v1/tickets/count"),
					Then: mockserver.ResponseString(http.StatusOK, `{"unread": 2, "opened": 5}`),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"tickets": {
						DisplayName: "Tickets",
						Fields: map[string]common.FieldMetadata{
							"number": {DisplayName: "number"},
							"title":  {DisplayName: "title"},
							"state":  {DisplayName: "state"},
						},
					},
					"tickets/count": {
						DisplayName: "Tickets/Count",
						Fields: map[string]common.FieldMetadata{
							"unread": {DisplayName: "unread"},
							"opened": {DisplayName: "opened"},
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
