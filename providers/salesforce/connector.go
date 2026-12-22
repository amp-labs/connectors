package salesforce

import (
	"maps"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/paramsbuilder"
	"github.com/amp-labs/connectors/common/substitutions/catalogreplacer"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm"
	crmcore "github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
	"github.com/amp-labs/connectors/providers/salesforce/internal/pardot"
)

// FieldNameIncludeAllFields is a special marker field returned by ListObjectMetadata
// for all objects. When supplied in a read request, it triggers a special read that
// includes all available fields in the response, ignoring any other requested fields.
// Therefore, this field should be supplied on its own.
const FieldNameIncludeAllFields = crm.SoqlSelectAllFields

// Connector provides integration with Salesforce provider.
//
// This implementation currently supports two functional modules:
//
//   - CRM: the primary Salesforce data module responsible for standard objects.
//   - Pardot: the Account Engagement module, implemented as a separate adapter.
//
// The CRM module is undergoing partial migration: some operations are implemented directly within Connector,
// while others are delegated to specialized sub-adapters (see below).
// These sub-adapters will be consolidated as the migration completes under "crm.Adapter".
type Connector struct {
	*components.ProxyResolver

	Client *common.JSONHTTPClient

	providerInfo *providers.ProviderInfo
	moduleInfo   *providers.ModuleInfo
	moduleID     common.ModuleID

	// provider is the provider name this connector reports. It allows the
	// same implementation to serve twin providers (e.g. salesforceJWT) that
	// share the underlying Salesforce APIs but differ in auth scheme.
	// Defaults to providers.Salesforce.
	provider providers.Provider

	// crmAdapter handles the core Salesforce CRM module.
	// It provides dedicated support for SalesforceCRM-specific functionality.
	crmAdapter *crm.Adapter

	// pardotAdapter handles the Salesforce Account Engagement (Pardot) module.
	// It provides dedicated support for Pardot-specific endpoints and metadata.
	pardotAdapter *pardot.Adapter

	// timestampColumn overrides the default "SystemModstamp" field used in
	// incremental read queries (Since/Until WHERE clauses). When empty,
	// "SystemModstamp" is used.
	timestampColumn                string
	alternateTimestampUsingObjects map[common.ObjectName]bool
}

// NewConnector returns a new Salesforce connector.
func NewConnector(opts ...Option) (*Connector, error) {
	params, err := paramsbuilder.Apply(parameters{}, opts,
		WithModule(providers.ModuleSalesforceCRM),
	)
	if err != nil {
		return nil, err
	}

	// Default the provider to Salesforce when not explicitly overridden.
	if params.provider == "" {
		params.provider = providers.Salesforce
	}

	conn, err := oldConstructor(params)
	if err != nil {
		return nil, err
	}

	conn.timestampColumn = params.timestampColumn
	conn.alternateTimestampUsingObjects = params.alternateTimestampUsingObjects

	connectorParams, err := newParams(opts)
	if err != nil {
		return nil, err
	}

	// Initialize the Pardot (Account Engagement) adapter if applicable.
	// Otherwise, initialize default Salesforce CRM module.
	// Operations are delegated to either one.
	moduleID := params.Module.Selection.ID
	if isPardotModule(moduleID) {
		conn.pardotAdapter, err = pardot.NewAdapter(connectorParams, conn.provider)
		if err != nil {
			return nil, err
		}

		conn.ProxyResolver = conn.pardotAdapter.Connector.ProxyResolver
	} else {
		conn.crmAdapter, err = crm.NewAdapter(connectorParams, conn.provider)
		if err != nil {
			return nil, err
		}

		conn.ProxyResolver = conn.crmAdapter.Connector.ProxyResolver
	}

	return conn, nil
}

// This constructor uses the old style parameters.
func oldConstructor(params *parameters) (*Connector, error) {
	conn := &Connector{
		Client: &common.JSONHTTPClient{
			HTTPClient: params.Client.Caller,
		},
		moduleID: params.Module.Selection.ID,
		provider: params.provider,
	}

	var err error

	conn.providerInfo, err = providers.ReadInfo(conn.Provider(), catalogVariables(params)...)
	if err != nil {
		return nil, err
	}

	conn.moduleInfo = conn.providerInfo.ReadModuleInfo(conn.moduleID)

	// Proxy actions use the base URL set on the HTTP client, so we need to set it here.
	conn.SetBaseURL(conn.moduleInfo.BaseURL)

	// Setup CRM error handler for methods that have not been moved to internal/crm.
	conn.Client.HTTPClient.ErrorHandler = crmcore.NewErrorHandler().Handle

	return conn, nil
}

// catalogVariables returns the substitution variables used to resolve this
// connector's ProviderInfo. Connection metadata is included alongside the
// workspace so that catalog entries may reference any metadata key, matching
// what components.NewProviderContext supplies to the module adapters.
//
// The metadata map is copied because the workspace entry is written into it,
// and callers should not observe that.
func catalogVariables(params *parameters) []catalogreplacer.CatalogVariable {
	metadata := maps.Clone(params.Metadata.Map)
	if metadata == nil {
		metadata = make(map[string]string)
	}

	metadata[catalogreplacer.VariableWorkspace] = params.Workspace.Name

	return paramsbuilder.NewCatalogVariables(metadata)
}

// Provider returns the connector provider. For twin providers such as
// salesforceJWT that reuse this implementation with a different auth scheme,
// this returns the configured provider name (defaulting to providers.Salesforce).
func (c *Connector) Provider() providers.Provider {
	if c.provider == "" {
		return providers.Salesforce
	}

	return c.provider
}

// String returns a string representation of the connector, which is useful for logging / debugging.
func (c *Connector) String() string {
	return c.Provider() + ".Connector"
}

// SetBaseURL
// TODO use components.Connector to inherit this method.
func (c *Connector) SetBaseURL(newURL string) {
	c.providerInfo.BaseURL = newURL
	c.moduleInfo.BaseURL = newURL
	c.HTTPClient().Base = newURL
}

// GetTimestampColumn returns the field name used in incremental-read WHERE
// clauses (Since/Until) for the given object. The configured alternate column
// applies only to objects that opted in via WithTimestampColumn's second
// argument; all other objects fall back to reader.DefaultTimestampColumn. Object
// names are matched case-insensitively.
func (c *Connector) GetTimestampColumn(objectName common.ObjectName) string {
	if c.timestampColumn != "" {
		if _, ok := c.alternateTimestampUsingObjects[common.ObjectName(strings.ToLower(string(objectName)))]; ok {
			return c.timestampColumn
		}
	}

	return reader.DefaultTimestampColumn
}

// AlternateTimestampUsingObjects returns a copy of the set of objects that
// opted into the alternate timestamp column configured via WithTimestampColumn.
// A copy is returned so callers cannot mutate connector state.
func (c *Connector) AlternateTimestampUsingObjects() map[common.ObjectName]bool {
	out := make(map[common.ObjectName]bool, len(c.alternateTimestampUsingObjects))
	maps.Copy(out, c.alternateTimestampUsingObjects)

	return out
}

func (c *Connector) getRestApiURL(paths ...string) (*urlbuilder.URL, error) {
	parts := append([]string{
		crmcore.RestAPISuffix, // scope URLs to API version
	}, paths...)

	return urlbuilder.New(c.getModuleURL(), parts...)
}

func (c *Connector) getDomainURL(paths ...string) (*urlbuilder.URL, error) {
	return urlbuilder.New(c.getModuleURL(), paths...)
}

// nolint: lll
// https://developer.salesforce.com/docs/atlas.en-us.api_tooling.meta/api_tooling/tooling_api_objects_eventrelayconfig.htm?q=EventRelayConfig
func (c *Connector) getURLEventRelayConfig(identifier string) (*urlbuilder.URL, error) {
	return urlbuilder.New(c.getModuleURL(), crmcore.URIToolingEventRelayConfig, identifier)
}

// Gateway access to URLs.
func (c *Connector) getModuleURL() string {
	return c.moduleInfo.BaseURL
}

func (c *Connector) getURIPartSobjectsDescribe(objectName string) (*urlbuilder.URL, error) {
	return urlbuilder.New(crmcore.URISobjects, objectName, "describe")
}

func (c *Connector) isPardotModule() bool {
	return c.pardotAdapter != nil
}

func isPardotModule(moduleID common.ModuleID) bool {
	return moduleID == providers.ModuleSalesforceAccountEngagement ||
		moduleID == providers.ModuleSalesforceAccountEngagementDemo
}

// TODO when new approach to modules is fully done this will be obsolete.
var supportedModules = common.Modules{ // nolint:gochecknoglobals
	providers.ModuleSalesforceCRM: common.Module{
		ID: providers.ModuleSalesforceCRM,
	},
	providers.ModuleSalesforceAccountEngagement: common.Module{
		ID: providers.ModuleSalesforceAccountEngagement,
	},
	providers.ModuleSalesforceAccountEngagementDemo: common.Module{
		ID: providers.ModuleSalesforceAccountEngagementDemo,
	},
}
