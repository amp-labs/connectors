package brex

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

// extractRecords returns the records under "items". Card accounts are listed as a top-level array.
func extractRecords(node *ajson.Node) ([]map[string]any, error) {
	if !node.IsArray() {
		return common.ExtractRecordsFromPath("items")(node)
	}

	arr, err := node.GetArray()
	if err != nil {
		return nil, err
	}

	return jsonquery.Convertor.ArrayToMap(arr)
}

// getNextRecordsCursor returns next_cursor, which Brex sets to null on the last page.
func getNextRecordsCursor(node *ajson.Node) (string, error) {
	if node.IsArray() {
		return "", nil
	}

	return jsonquery.New(node).StrWithDefault("next_cursor", "")
}
