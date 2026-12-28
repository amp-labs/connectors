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
			Name:       "Describe generated, hand-written and new objects",
			Input:      []string{"transactions", "departments", "cards", "funds", "vendors/credits", "cards/physical", "trips"},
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
							"fund_id": {
								DisplayName:  "fund_id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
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
					// cards is no longer in Ramp's spec and is kept in manual-objects.json.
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
					// The spec declares "data" as an array of arrays; the script zooms into it.
					"vendors/credits": {
						DisplayName: "Vendor Credits",
						Fields: map[string]common.FieldMetadata{
							"vendor_id": {
								DisplayName:  "vendor_id",
								ValueType:    common.ValueTypeString,
								ProviderType: "string",
							},
							"total_amount": {
								DisplayName: "total_amount",
								ValueType:   common.ValueTypeOther,
							},
						},
					},
					"cards/physical": {
						DisplayName: "Physical Cards",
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
					// trips used to be defined by hand with title-case field names; it is now generated.
					"trips": {
						DisplayName: "Trips",
						Fields: map[string]common.FieldMetadata{
							"name": {
								DisplayName:  "name",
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
