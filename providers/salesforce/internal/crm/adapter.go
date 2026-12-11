package crm

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/internal/components/deleter"
	"github.com/amp-labs/connectors/internal/components/operations"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/batch"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/metadata"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/search"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
)

const SoqlSelectAllFields = core.SoqlSelectAllFields

// CheckSoqlQueryRequest returns a custom mock condition for matching a SOQL query.
// The expected SELECT fields can be provided directly in the query or supplied
// separately as variadic arguments when the query template contains a %v placeholder.
// NOTE: This function is temporarily exported. Eventually, all callers should
// be moved under the crm package.
func CheckSoqlQueryRequest(queryOrTemplate string, expectedFields ...string) mockcond.CustomCondition {
	expectedQuery := queryOrTemplate
	if len(expectedFields) != 0 {
		expectedQuery = fmt.Sprintf(queryOrTemplate, strings.Join(expectedFields, ","))
	}

	return core.CheckSoqlQueryRequest(expectedQuery)
}

// AssertSoqlQuery verifies that the actual SOQL query matches the expected query.
// The order of SELECT fields is ignored; all other parts of the query must match exactly.
// NOTE: This function is temporarily exported. Eventually, all callers should
// be moved under the crm package.
func AssertSoqlQuery(t *testing.T, actualQuery, expectedQuery string) {
	t.Helper()

	result := core.CompareSoqlQuery(actualQuery, expectedQuery)
	result.Validate(t, "SOQL query")
}

// Adapter handles CRUD operations (at the moment: delete only) against Salesforce's REST API.
// It abstracts API endpoint construction, versioning, and JSON response processing
// specific to the Salesforce CRUD feature.
type Adapter struct {
	// Basic connector
	*components.Connector

	// Require authenticated client
	common.RequireAuthenticatedClient

	// Supported operations
	components.Deleter

	// CRM module sub-adapters.
	// These delegate specialized subsets of CRM functionality to keep Connector modular and prevent code bloat.
	customAdapter  *metadata.Adapter // used for connectors.UpsertMetadataConnector capabilities.
	batchAdapter   *batch.Adapter    // used for connectors.BatchWriteConnector capabilities.
	searchStrategy *search.Strategy  // used for connectors.SearchConnector capabilities.
}

// NewAdapter creates a new crm Adapter configured to work with Salesforce's APIs.
// The provider argument allows twin providers (e.g. salesforceJWT) to reuse this
// adapter under a different provider name. Pass providers.Salesforce for the
// default Salesforce connector.
func NewAdapter(params *common.ConnectorParams, provider providers.Provider) (*Adapter, error) {
	return components.Initialize(provider, *params, constructor)
}

func constructor(base *components.Connector) (*Adapter, error) {
	adapter := &Adapter{Connector: base}

	adapter.Deleter = deleter.NewHTTPDeleter(
		adapter.HTTPClient().Client,
		components.NewEmptyEndpointRegistry(),
		adapter.ProviderContext.Module(),
		operations.DeleteHandlers{
			BuildRequest:  adapter.buildDeleteRequest,
			ParseResponse: adapter.parseDeleteResponse,
			ErrorHandler:  core.NewErrorHandler().Handle,
		},
	)

	// Delegate selected CRM functionality to internal adapters to
	// prevent this package from growing too large. These adapters
	// effectively "inline" specialized responsibilities while sharing
	// the same HTTP and module context.
	adapter.customAdapter = metadata.NewAdapter(adapter.HTTPClient(), adapter.JSONHTTPClient(), adapter.ModuleInfo())
	adapter.batchAdapter = batch.NewAdapter(adapter.HTTPClient(), adapter.ModuleInfo())
	adapter.searchStrategy = search.NewStrategy(adapter.JSONHTTPClient(), adapter.ModuleInfo())

	return adapter, nil
}

func (a Adapter) UpsertMetadata(
	ctx context.Context, params *common.UpsertMetadataParams,
) (*common.UpsertMetadataResult, error) {
	// Delegated.
	return a.customAdapter.UpsertMetadata(ctx, params)
}

func (a Adapter) DeleteMetadata(
	ctx context.Context, params *common.DeleteMetadataParams,
) (*common.DeleteMetadataResult, error) {
	// Delegated.
	return a.customAdapter.DeleteMetadata(ctx, params)
}

func (a Adapter) BatchWrite(ctx context.Context, params *common.BatchWriteParam) (*common.BatchWriteResult, error) {
	// Delegated.
	return a.batchAdapter.BatchWrite(ctx, params)
}

func (a Adapter) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	// Delegated.
	return a.searchStrategy.Search(ctx, params)
}

func (a Adapter) DeployMetadataZip(ctx context.Context, zipData []byte) (string, error) {
	// Delegated.
	return a.customAdapter.DeployMetadataZip(ctx, zipData)
}

func (a Adapter) DeployMetadataZipWithTests(
	ctx context.Context, zipData []byte, testLevel metadata.TestLevel, runTests []string,
) (string, error) {
	// Delegated.
	return a.customAdapter.DeployMetadataZipWithTests(ctx, zipData, testLevel, runTests)
}

func (a Adapter) CheckDeployStatus(ctx context.Context, deployID string) (*metadata.DeployResult, error) {
	// Delegated.
	return a.customAdapter.CheckDeployStatus(ctx, deployID)
}

func (a Adapter) CancelDeploy(ctx context.Context, deployID string) (*metadata.CancelDeployResult, error) {
	// Delegated.
	return a.customAdapter.CancelDeploy(ctx, deployID)
}

// Gateway access to URLs.
func (a Adapter) getModuleURL() string {
	return a.ModuleInfo().BaseURL
}

// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_sobject_retrieve_delete.htm
func (a Adapter) getDeleteURL(objectName, recordID string) (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), core.URISobjects, objectName, recordID)
}
