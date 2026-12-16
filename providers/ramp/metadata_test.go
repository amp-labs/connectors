package ramp

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
)

func TestListObjectMetadata(t *testing.T) { //nolint:funlen
	t.Parallel()

	tests := []testconn.TestCaseListObjectMetadata{
		{
			Name:         "At least one object name must be queried",
			Input:        nil,
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:       "Unknown object returns ErrObjectNotSupported",
			Input:      []string{"butterflies"},
			Server:     mockserver.Dummy(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{},
				Errors: map[string]error{
					"butterflies": common.ErrObjectNotSupported,
				},
			},
		},
		{
			Name:       "Describe generated, hand-written and legacy objects",
			Input:      []string{"transactions", "funds", "vendors/credits", "cards"},
			Server:     mockserver.Dummy(),
			Comparator: testconn.ComparatorSubsetMetadata,
			Expected: &common.ListObjectMetadataResult{
				Result: map[string]common.ObjectMetadata{
					"transactions": {
						DisplayName: "Transactions",
						Fields: map[string]common.FieldMetadata{
							"id": {
								DisplayName:  "id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"merchant_name": {
								DisplayName:  "merchant_name",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"amount": {
								DisplayName:  "amount",
								ValueType:    common.ValueTypeOther,
								ProviderType: "number",
							},
						},
					},
					"funds": {
						DisplayName: "Funds",
						Fields: map[string]common.FieldMetadata{
							"id": {
								DisplayName:  "id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"display_name": {
								DisplayName:  "display_name",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
						},
					},
					"vendors/credits": {
						DisplayName: "Vendor Credits",
						Fields: map[string]common.FieldMetadata{
							"vendor_id": {
								DisplayName:  "Vendor Id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"total_amount": {
								DisplayName:  "Total Amount",
								ValueType:    common.ValueTypeOther,
								ProviderType: "object",
							},
						},
					},
					"cards": {
						DisplayName: "Cards",
						Fields: map[string]common.FieldMetadata{
							"last_four": {
								DisplayName:  "last_four",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
						},
					},
				},
				Errors: map[string]error{},
			},
			ExpectedErrs: nil,
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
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
		Module:              common.ModuleRoot,
		AuthenticatedClient: &http.Client{},
	})
	if err != nil {
		return nil, err
	}

	connector.SetUnitTestBaseURL(serverURL)

	return connector, nil
}
