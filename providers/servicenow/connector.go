package servicenow

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/internal/components/operations"
	"github.com/amp-labs/connectors/internal/components/reader"
	"github.com/amp-labs/connectors/internal/components/schema"
	"github.com/amp-labs/connectors/internal/components/writer"
	"github.com/amp-labs/connectors/providers"
)

const (
	restAPIPrefix = "api"
)

type Connector struct {
	// Basic connector
	*components.Connector

	// Require authenticated client
	common.RequireAuthenticatedClient
	// Require workspace
	common.RequireWorkspace

	// Supported operations
	components.SchemaProvider
	components.Reader
	components.Writer
}

func NewConnector(params common.ConnectorParams) (*Connector, error) {
	return components.Init(providers.ServiceNow, params, constructor)
}

// NewPKCEConnector builds the same connector under the ServiceNowPKCE twin
// provider. The APIs are identical; the two providers differ only in the OAuth
// grant (authorization code with PKCE, which lets an instance register the app
// as a public client with no client secret).
func NewPKCEConnector(params common.ConnectorParams) (*Connector, error) {
	return components.Init(providers.ServiceNowPKCE, params, constructor)
}

// NewClientCredentialsConnector builds the same connector under the
// ServiceNowClientCredentials twin provider, where each connection supplies the
// client ID and secret of an OAuth app registered in the customer's instance.
func NewClientCredentialsConnector(params common.ConnectorParams) (*Connector, error) {
	return components.Init(providers.ServiceNowClientCredentials, params, constructor)
}

func constructor(_ common.ConnectorParams, base *components.Connector) (*Connector, error) {
	connector := &Connector{Connector: base}

	registry, err := components.NewEndpointRegistry(supportedOperations())
	if err != nil {
		return nil, err
	}

	// Set the metadata provider for the connector
	connector.SchemaProvider = schema.NewObjectSchemaProvider(
		connector.HTTPClient().Client,
		schema.FetchModeSerial,
		operations.SingleObjectMetadataHandlers{
			// Retrieving metadata using individual object calls can lead to rate limiting issues.
			// Additionally, the rate limits may vary depending on the caller's roles.
			BuildRequest:  connector.buildSingleObjectMetadataRequest,
			ParseResponse: connector.parseSingleObjectMetadataResponse,
		},
	)

	// Set the read provider for the connector
	connector.Reader = reader.NewHTTPReader(
		connector.HTTPClient().Client,
		registry,
		common.ModuleRoot,
		operations.ReadHandlers{
			BuildRequest:  connector.buildReadRequest,
			ParseResponse: connector.parseReadResponse,
			ErrorHandler:  common.InterpretError,
		},
	)

	// Set the write provider for the connector
	connector.Writer = writer.NewHTTPWriter(
		connector.HTTPClient().Client,
		registry,
		common.ModuleRoot,
		operations.WriteHandlers{
			BuildRequest:  connector.buildWriteRequest,
			ParseResponse: connector.parseWriteResponse,
			ErrorHandler:  common.InterpretError,
		},
	)

	return connector, nil
}
