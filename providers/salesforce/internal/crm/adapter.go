package crm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/amp-labs/connectors"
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

// SoqlSelectAllFields is a special marker field returned by ListObjectMetadata
// for all objects. When supplied in a read request, it triggers a special read that
// includes all available fields in the response, ignoring any other requested fields.
// Therefore, this field should be supplied on its own.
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

var (
	_ connectors.ObjectMetadataConnector = (*Adapter)(nil)
	_ connectors.UpsertMetadataConnector = (*Adapter)(nil)
	_ connectors.DeleteMetadataConnector = (*Adapter)(nil)
	_ connectors.BatchWriteConnector     = (*Adapter)(nil)
	_ connectors.DeleteConnector         = (*Adapter)(nil)
	_ connectors.SearchConnector         = (*Adapter)(nil)
)

type (
	metadataStrategy = metadata.Strategy
	batchStrategy    = batch.Strategy
	searchStrategy   = search.Strategy
)

// Adapter handles CRUD operations (at the moment: delete only) against Salesforce's REST API.
// It abstracts API endpoint construction, versioning, and JSON response processing
// specific to the Salesforce CRUD feature.
type Adapter struct {
	*core.Base

	// Supported operations
	components.Deleter

	// CRM module features.
	// These embed specialized subsets of CRM functionality to keep Connector modular and prevent code bloat.
	*metadataStrategy
	*batchStrategy
	*searchStrategy
}

// NewAdapter creates a new crm Adapter configured to work with Salesforce's APIs.
// The provider argument allows twin providers (e.g. salesforceJWT) to reuse this
// adapter under a different provider name. Pass providers.Salesforce for the
// default Salesforce connector.
func NewAdapter(params *common.ConnectorParams, provider providers.Provider) (*Adapter, error) {
	base, err := core.NewBase(*params, provider)
	if err != nil {
		return nil, err
	}

	adapter := &Adapter{
		Base: base,
	}

	adapter.Deleter = deleter.NewHTTPDeleter(
		adapter.HTTPClient().Client,
		components.NewEmptyEndpointRegistry(),
		adapter.ProviderContext.Module(),
		operations.DeleteHandlers{
			BuildRequest:  adapter.buildDeleteRequest,
			ParseResponse: adapter.parseDeleteResponse,
			ErrorHandler:  base.ErrorHandler,
		},
	)

	// Embed selected CRM functionality to internal strategies to
	// prevent this package from growing too large. These strategies
	// effectively "inline" specialized responsibilities while sharing
	// the same HTTP and module context represented by base.
	adapter.metadataStrategy = metadata.NewStrategy(base)
	adapter.batchStrategy = batch.NewStrategy(base)
	adapter.searchStrategy = search.NewStrategy(base)

	return adapter, nil
}

// Gateway access to URLs.
func (a Adapter) getModuleURL() string {
	return a.ModuleInfo().BaseURL
}

// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_sobject_retrieve_delete.htm
func (a Adapter) getDeleteURL(objectName, recordID string) (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), core.URISobjects, objectName, recordID)
}
