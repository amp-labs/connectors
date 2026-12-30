package files

import (
	_ "embed"

	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
)

var (
	// Static file containing openapi spec.
	//
	//go:embed developer-api.json
	apiFile []byte

	// ManualObjects holds hand-authored list schemas the OpenAPI extractor cannot produce.
	//
	//go:embed manual-objects.json
	ManualObjects []byte

	OpenApiFile = api.NewFile(apiFile)               //nolint:gochecknoglobals
	OutputDir   = "providers/ramp/internal/metadata" //nolint:gochecknoglobals
)
