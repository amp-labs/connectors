package lever

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestListObjectMetadata(t *testing.T) { // nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	opportunitiesResponse := testutils.DataFromFile(t, "opportunities.json")
	requisitionFieldsResponse := testutils.DataFromFile(t, "requisition_fields.json")

	tests := []testconn.TestCaseListObjectMetadata{
		{
			Name:  "Successfully describe multiple objects with metadata",
			Input: []string{"opportunities", "requisition_fields"},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: []mockserver.Case{{
					If:   mockcond.Path("/v1/opportunities"),
					Then: mockserver.Response(http.StatusOK, opportunitiesResponse),
				}, {
					If:   mockcond.Path("/v1/requisition_fields"),
					Then: mockserver.Response(http.StatusOK, requisitionFieldsResponse),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"opportunities": {
						DisplayName: "Opportunities",
						Fields: map[string]common.FieldMetadata{
							"id":                  {DisplayName: "id"},
							"name":                {DisplayName: "name"},
							"contact":             {DisplayName: "contact"},
							"headline":            {DisplayName: "headline"},
							"stage":               {DisplayName: "stage"},
							"confidentiality":     {DisplayName: "confidentiality"},
							"location":            {DisplayName: "location"},
							"phones":              {DisplayName: "phones"},
							"emails":              {DisplayName: "emails"},
							"links":               {DisplayName: "links"},
							"archived":            {DisplayName: "archived"},
							"tags":                {DisplayName: "tags"},
							"sources":             {DisplayName: "sources"},
							"stageChanges":        {DisplayName: "stageChanges"},
							"origin":              {DisplayName: "origin"},
							"sourcedBy":           {DisplayName: "sourcedBy"},
							"owner":               {DisplayName: "owner"},
							"followers":           {DisplayName: "followers"},
							"applications":        {DisplayName: "applications"},
							"createdAt":           {DisplayName: "createdAt"},
							"updatedAt":           {DisplayName: "updatedAt"},
							"lastInteractionAt":   {DisplayName: "lastInteractionAt"},
							"lastAdvancedAt":      {DisplayName: "lastAdvancedAt"},
							"snoozedUntil":        {DisplayName: "snoozedUntil"},
							"urls":                {DisplayName: "urls"},
							"isAnonymized":        {DisplayName: "isAnonymized"},
							"dataProtection":      {DisplayName: "dataProtection"},
							"opportunityLocation": {DisplayName: "opportunityLocation"},
						},
						FieldsMap: map[string]string{
							"id":                  "id",
							"name":                "name",
							"contact":             "contact",
							"headline":            "headline",
							"stage":               "stage",
							"confidentiality":     "confidentiality",
							"location":            "location",
							"phones":              "phones",
							"emails":              "emails",
							"links":               "links",
							"archived":            "archived",
							"tags":                "tags",
							"sources":             "sources",
							"stageChanges":        "stageChanges",
							"origin":              "origin",
							"sourcedBy":           "sourcedBy",
							"owner":               "owner",
							"followers":           "followers",
							"applications":        "applications",
							"createdAt":           "createdAt",
							"updatedAt":           "updatedAt",
							"lastInteractionAt":   "lastInteractionAt",
							"lastAdvancedAt":      "lastAdvancedAt",
							"snoozedUntil":        "snoozedUntil",
							"urls":                "urls",
							"isAnonymized":        "isAnonymized",
							"dataProtection":      "dataProtection",
							"opportunityLocation": "opportunityLocation",
						},
					},
					"requisition_fields": {
						DisplayName: "Requisition_fields",
						Fields: map[string]common.FieldMetadata{
							"id":         {DisplayName: "id"},
							"text":       {DisplayName: "text"},
							"type":       {DisplayName: "type"},
							"isRequired": {DisplayName: "isRequired"},
						},
						FieldsMap: map[string]string{
							"id":         "id",
							"text":       "text",
							"type":       "type",
							"isRequired": "isRequired",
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
	connector, err := NewConnector(common.ConnectorParams{
		AuthenticatedClient: mockutils.NewClient(),
	})
	if err != nil {
		return nil, err
	}

	// for testing we want to redirect calls to our mock server
	connector.SetBaseURL(mockutils.ReplaceURLOrigin(connector.HTTPClient().Base, serverURL))

	return connector, nil
}
