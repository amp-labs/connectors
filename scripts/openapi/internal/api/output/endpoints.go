package output

import (
	"path/filepath"
	"slices"

	"github.com/amp-labs/connectors/internal/httpkit"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/pipeline"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
)

const EndpointsFile = "endpoints.json"

func WriteEndpoints(dirName string,
	readPipe, createPipe, updatePipe, deletePipe *pipeline.Pipeline[spec.Schema],
) error {
	pipelines := map[string]*pipeline.Pipeline[spec.Schema]{
		"read":   readPipe,
		"create": createPipe,
		"update": updatePipe,
		"delete": deletePipe,
	}

	for key, value := range pipelines {
		if value == nil {
			delete(pipelines, key)
		}
	}

	for _, pipe := range pipelines {
		if err := validate(*pipe); err != nil {
			return err
		}
	}

	return Write(
		filepath.Join(dirName, EndpointsFile),
		extractEndpoints(pipelines),
	)
}

func extractEndpoints(pipelines map[string]*pipeline.Pipeline[spec.Schema]) any {
	result := make(map[string]*Actions)

	for action, pipe := range pipelines {
		for _, object := range pipe.List() {
			actions, ok := result[object.ObjectName]
			if !ok {
				actions = &Actions{}
				result[object.ObjectName] = actions
			}

			endpoint := &Endpoint{
				URL:         object.UrlPath,
				Operation:   object.Operation,
				ResponseKey: responseKey(object),
				PathIds:     httpkit.ExtractPathIds(object.UrlPath),
			}

			switch action {
			case "read":
				actions.Read = endpoint
			case "create":
				actions.Create = endpoint
			case "update":
				actions.Update = endpoint
			case "delete":
				actions.Delete = endpoint
			}
		}
	}

	return result
}

// responseKey is the name of the property holding the items,
// or the full path when the endpoint was configured with a zoom, ex: ["data", ""].
func responseKey(object spec.Schema) any {
	if len(object.ResponseZoom) != 0 {
		return append(slices.Clone(object.ResponseZoom), object.ResponseKey)
	}

	if object.ResponseKey == "" {
		// Omit from the output.
		return nil
	}

	return object.ResponseKey
}

type Actions struct {
	Read   *Endpoint `json:"read,omitempty"`
	Create *Endpoint `json:"create,omitempty"`
	Update *Endpoint `json:"update,omitempty"`
	Delete *Endpoint `json:"delete,omitempty"`
}

type Endpoint struct {
	URL         string   `json:"url,omitempty"`
	Operation   string   `json:"operation,omitempty"`
	ResponseKey any      `json:"responseKey,omitempty"`
	PathIds     []string `json:"pathIds,omitempty"`
}
