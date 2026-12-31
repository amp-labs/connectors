package core

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/providers"
)

type Base struct {
	// Basic connector
	components.Connector

	// Require authenticated client
	common.RequireAuthenticatedClient

	ErrorHandler common.ErrorHandler
}

func NewBase(params common.ConnectorParams, provider providers.Provider) (*Base, error) {
	return components.Init(provider, params, constructor)
}

func constructor(params common.ConnectorParams, base *components.Connector) (*Base, error) {
	errorHandler := NewErrorHandler().Handle
	base.SetErrorHandler(errorHandler)

	return &Base{
		Connector:    *base,
		ErrorHandler: errorHandler,
	}, nil
}

// GetCompositeUrl returns URL endpoint to execute a series of REST API requests in a single call.
// https://developer.salesforce.com/docs/platform/api-rest/guide/resources-composite-composite-post.html
func (b Base) GetCompositeUrl() (*urlbuilder.URL, error) {
	return urlbuilder.New(b.ModuleInfo().BaseURL, RestAPISuffix, "composite")
}

func (b Base) GetRelativeUrlSobjectsDescribe(objectName string) (*urlbuilder.URL, error) {
	return urlbuilder.New(URISobjects, objectName, "describe")
}
