package search

import (
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

type Strategy struct {
	base *core.Base
}

func NewStrategy(base *core.Base) *Strategy {
	return &Strategy{base: base}
}

func (s Strategy) getModuleURL(paths ...string) (*urlbuilder.URL, error) {
	return urlbuilder.New(s.base.ModuleInfo().BaseURL, paths...)
}

// getQueryURL returns the URL of a SOQL REST resource, see crmcore.QueryEndpoint.
// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_query.htm
func (s Strategy) getQueryURL(endpoint string) (*urlbuilder.URL, error) {
	return urlbuilder.New(s.base.ModuleInfo().BaseURL, core.RestAPISuffix, endpoint)
}
