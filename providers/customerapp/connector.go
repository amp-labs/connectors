package customerapp

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/interpreter"
	"github.com/amp-labs/connectors/common/paramsbuilder"
	"github.com/amp-labs/connectors/common/substitutions"
	"github.com/amp-labs/connectors/common/substitutions/catalogreplacer"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers"
)

const (
	ApiVersion = "v1"

	metadataKeyRegion = "region"
	defaultRegion     = "api" // US host prefix; EU is "api-eu".
)

type Connector struct {
	BaseURL string
	Client  *common.JSONHTTPClient
	Module  common.Module
}

func NewConnector(opts ...Option) (conn *Connector, outErr error) {
	params, err := paramsbuilder.Apply(parameters{}, opts)
	if err != nil {
		return nil, err
	}

	httpClient := params.Client.Caller
	conn = &Connector{
		Client: &common.JSONHTTPClient{
			HTTPClient: httpClient,
		},
	}

	// Read provider info. The base URL depends on the region metadata.
	providerInfo, err := providers.ReadInfo(conn.Provider(), catalogVars(params.metadata)...)
	if err != nil {
		return nil, err
	}

	// connector and its client must mirror base url and provide its own error parser
	conn.setBaseURL(providerInfo.BaseURL)
	conn.Client.HTTPClient.ErrorHandler = interpreter.ErrorHandler{
		JSON: interpreter.NewFaultyResponder(errorFormats, statusCodeMapping),
	}.Handle

	return conn, nil
}

// catalogVars turns metadata into catalog variables. Region is always included
// because ReadInfo skips substitution entirely when given no variables,
// which would leave the region template unresolved in the base URL.
func catalogVars(metadata map[string]string) []catalogreplacer.CatalogVariable {
	vars := paramsbuilder.NewCatalogVariables(substitutions.Registry[string](metadata))

	if _, ok := metadata[metadataKeyRegion]; !ok {
		vars = append(vars, catalogreplacer.CustomCatalogVariable{
			Plan: catalogreplacer.SubstitutionPlan{From: metadataKeyRegion, To: defaultRegion},
		})
	}

	return vars
}

func (c *Connector) Provider() providers.Provider {
	return providers.CustomerJourneysApp
}

func (c *Connector) String() string {
	return c.Provider() + ".Connector"
}

func (c *Connector) getURL(arg string) (*urlbuilder.URL, error) {
	return urlbuilder.New(c.BaseURL, ApiVersion, arg)
}

func (c *Connector) setBaseURL(newURL string) {
	c.BaseURL = newURL
	c.Client.HTTPClient.Base = newURL
}
