package ramp

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

// extractRecords returns the function locating records of the given object in the response.
func extractRecords(objectName string) common.RecordsFunc {
	path := recordsPath.Get(objectName)

	if nestedArrayObjects.Has(objectName) {
		return extractNestedRecords(path)
	}

	return common.ExtractRecordsFromPath(path)
}

// extractNestedRecords collects records from an array of arrays, ex: {"data": [[{...}, {...}]]}.
//
// Ramp's spec contradicts itself: the schema declares an array of arrays while the example shows a flat array.
// Therefore, records which are not wrapped in an inner array are accepted too.
func extractNestedRecords(path string) common.RecordsFunc {
	return func(node *ajson.Node) ([]map[string]any, error) {
		items, err := jsonquery.New(node).ArrayRequired(path)
		if err != nil {
			return nil, err
		}

		records := make([]*ajson.Node, 0, len(items))

		for _, item := range items {
			if !item.IsArray() {
				records = append(records, item)

				continue
			}

			nested, err := item.GetArray()
			if err != nil {
				return nil, err
			}

			records = append(records, nested...)
		}

		return jsonquery.Convertor.ArrayToMap(records)
	}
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
