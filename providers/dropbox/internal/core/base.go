package core

import "github.com/amp-labs/connectors/internal/components"

// Base is the shared Dropbox connector foundation (provider context and JSON HTTP client).
type Base struct {
	*components.Connector
}

// NewBase wraps the components.Connector constructed during connector Init.
func NewBase(connector *components.Connector) *Base {
	return &Base{Connector: connector}
}
