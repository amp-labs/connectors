package ramp

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

// extractRecords returns the records under the "data" key, or the response itself when it is a
// top-level array. Ramp's spec documents unified-requests as a top-level array, but the endpoint
// paginates like the others and its schema is marked unstable, so both shapes are accepted.
func extractRecords(node *ajson.Node) ([]map[string]any, error) {
	if !node.IsArray() {
		return common.ExtractRecordsFromPath(data)(node)
	}

	arr, err := node.GetArray()
	if err != nil {
		return nil, err
	}

	return jsonquery.Convertor.ArrayToMap(arr)
}

// makeNextRecordsURL extracts the next page URL from page.next in the response.
// Ramp returns the full next-page URL or null when there are no more pages.
func makeNextRecordsURL(node *ajson.Node) (string, error) {
	nextURL, err := jsonquery.New(node, "page").StringOptional("next")
	if err != nil || nextURL == nil {
		return "", nil //nolint:nilerr
	}

	return *nextURL, nil
}
