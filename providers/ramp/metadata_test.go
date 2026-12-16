package ramp

import (
	"net/http/httptest"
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
			Name:       "Describe multiple objects",
			Input:      []string{"transactions", "departments", "cards"},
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
					"departments": {
						DisplayName: "Departments",
						Fields: map[string]common.FieldMetadata{
							"id": {
								DisplayName:  "id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"name": {
								DisplayName:  "name",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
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
							"state": {
								DisplayName:  "state",
								ValueType:    common.ValueTypeSingleSelect,
								ProviderType: "string",
								Values: []common.FieldValue{
									{Value: "ACTIVE", DisplayValue: "ACTIVE"},
									{Value: "CHIP_LOCKED", DisplayValue: "CHIP_LOCKED"},
									{Value: "SUSPENDED", DisplayValue: "SUSPENDED"},
									{Value: "TERMINATED", DisplayValue: "TERMINATED"},
									{Value: "UNACTIVATED", DisplayValue: "UNACTIVATED"},
								},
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
				return constructTestConnector(tt.Server)
			})
		})
	}
}

func constructTestConnector(server *httptest.Server) (*Connector, error) {
	connector, err := NewConnector(common.ConnectorParams{
		Module:              common.ModuleRoot,
		AuthenticatedClient: server.Client(),
	})
	if err != nil {
		return nil, err
	}

	connector.SetUnitTestMockServerBaseUrl(server.URL)

	return connector, nil
}
