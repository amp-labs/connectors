package core

import (
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/bamboohr/metadata"
)

const APIVersion = "v1"

// ObjectURL builds a BambooHR REST URL from the provider base URL and catalog object path.
// ProviderInfo.BaseURL is https://{workspace}.bamboohr.com/api; the version segment is applied here.
func ObjectURL(baseURL, objectPath string) (*urlbuilder.URL, error) {
	return urlbuilder.New(baseURL, APIVersion, objectPath)
}

// ObjectURLForName resolves metadata.Catalog.ReadPath and builds the v1 API URL.
// Read, write, and delete share this helper (Zoom keeps the same shape on core.Base.GetReadURL).
func ObjectURLForName(baseURL, objectName string) (*urlbuilder.URL, error) {
	path, err := metadata.Catalog.ReadPath(objectName)
	if err != nil {
		return nil, err
	}

	return ObjectURL(baseURL, path)
}
