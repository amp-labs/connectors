package metadata

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

const (
	apiVersion    = "60.0"
	versionPrefix = "v"
	version       = versionPrefix + apiVersion
)

type Strategy struct {
	base *core.Base

	XMLClient *common.XMLHTTPClient
}

func NewStrategy(base *core.Base) *Strategy {
	return &Strategy{
		base: base,
		XMLClient: &common.XMLHTTPClient{
			HTTPClient: base.HTTPClient(),
		},
	}
}

func (a *Strategy) getModuleURL() string {
	return a.base.ModuleInfo().BaseURL
}

func (a *Strategy) getSoapURL() (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), "services/Soap/m", apiVersion)
}

func (a *Strategy) getQueryURL() (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), "services/data", version, "query")
}

func (a *Strategy) getUserInfoURL() (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), "services/oauth2/userinfo")
}

func (a *Strategy) getSobjectsURL(objectName string) (*urlbuilder.URL, error) {
	return urlbuilder.New(a.getModuleURL(), "services/data", version, "sobjects", objectName)
}
