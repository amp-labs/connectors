package batch

import (
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/httpkit"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

// Strategy handles batched record operations (create/update) against Salesforce's REST API.
// It abstracts endpoint construction, versioning, and JSON response handling for the Batch feature.
type Strategy struct {
	base *core.Base

	Client *common.JSONHTTPClient
}

// NewStrategy creates a new batch Strategy configured to work with Salesforce's composite APIs.
//
// Salesforce CRM client is used as a prototype a copy of which treats 400 BadRequest as permittable.
func NewStrategy(base *core.Base) *Strategy {
	shouldHandleError := func(response *http.Response) bool {
		// 2xx is allowed as well as 400 BadRequest.
		// All other responses need error handling.
		return !httpkit.Status2xx(response.StatusCode) && response.StatusCode != http.StatusBadRequest
	}

	jsonHTTPClient := &common.JSONHTTPClient{
		HTTPClient: &common.HTTPClient{
			Client:            base.HTTPClient().Client, // same authentication as Salesforce CRM
			ErrorHandler:      base.ErrorHandler,        // same understanding of error format as Salesforce CRM
			ShouldHandleError: shouldHandleError,        // differs from CRM
		},
	}

	return &Strategy{
		base:   base,
		Client: jsonHTTPClient,
	}
}

func (a *Strategy) getModuleURL() string {
	return a.base.ModuleInfo().BaseURL
}

// getCreateURL builds the endpoint for creating multiple records across one or more object types.
//
// nolint:lll
// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_composite_sobjects_collections_create.htm
func (a *Strategy) getCreateURL() (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), core.RestAPISuffix, "/composite/sobjects")
}

// getUpdateURL builds the endpoint for updating multiple records across one or more object types.
//
// nolint:lll
// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_composite_sobjects_collections_update.htm
func (a *Strategy) getUpdateURL() (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), core.RestAPISuffix, "/composite/sobjects")
}
