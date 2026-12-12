package files

import (
	_ "embed"
)

var (
	// SpecFile is the static file containing the Ramp OpenAPI spec.
	//
	//go:embed developer-api.json
	SpecFile []byte

	// ManualObjects holds hand-authored list schemas the OpenAPI extractor cannot produce.
	//
	//go:embed manual-objects.json
	ManualObjects []byte

	OutputDir = "providers/ramp/internal/metadata" //nolint:gochecknoglobals
)
