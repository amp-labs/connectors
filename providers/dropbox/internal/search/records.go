package search

import (
	"fmt"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

func parseFileSearchList(
	wantedName string, params *common.SearchParams, resp *common.JSONHTTPResponse,
) (*common.SearchResult, error) {
	if wantedName == "" {
		return nil, fmt.Errorf("%w: missing file name for search_v2 result filtering", ErrInvalidSearchFilter)
	}

	return common.ParseResult(
		resp,
		searchMatchMetadataRecordsExactFileName(wantedName),
		nextSearchCursor,
		readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField("id")),
		params.Fields,
	)
}

// parseMetadataPathSearch maps a get_metadata response into a Search result.
// The RPC returns one metadata object, so at most one file row is emitted after
// filtering out folders and other non-file .tag values.
func parseMetadataPathSearch(params *common.SearchParams, resp *common.JSONHTTPResponse) (*common.SearchResult, error) {
	return common.ParseResult(
		resp,
		singleActiveFileMetadataRecords,
		func(*ajson.Node) (string, error) { return "", nil },
		readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField("id")),
		params.Fields,
	)
}

// singleActiveFileMetadataRecords returns zero or one file node from get_metadata JSON.
func singleActiveFileMetadataRecords(node *ajson.Node) ([]*ajson.Node, error) {
	if node == nil || node.IsNull() {
		return nil, nil
	}

	isFile, err := isFileMetadataTag(node)
	if err != nil {
		return nil, err
	}

	if !isFile {
		return nil, nil
	}

	return []*ajson.Node{node}, nil
}

func isFileMetadataTag(node *ajson.Node) (bool, error) {
	tag, err := jsonquery.New(node).StringOptional(".tag")
	if err != nil {
		return false, err
	}

	return tag != nil && *tag == "file", nil
}

func searchMatchMetadataRecordsExactFileName(wantedName string) func(*ajson.Node) ([]*ajson.Node, error) {
	return func(node *ajson.Node) ([]*ajson.Node, error) {
		matches, err := extractSearchMatchMetadata(node)
		if err != nil {
			return nil, err
		}

		return filterExactFileNameMatches(matches, wantedName)
	}
}

func extractSearchMatchMetadata(node *ajson.Node) ([]*ajson.Node, error) {
	matches, err := jsonquery.New(node).ArrayOptional("matches")
	if err != nil {
		return nil, err
	}

	if len(matches) == 0 {
		return nil, nil
	}

	records := make([]*ajson.Node, 0, len(matches))

	for _, match := range matches {
		metadata, metaErr := jsonquery.New(match).ObjectRequired("metadata")
		if metaErr != nil {
			return nil, metaErr
		}

		fileMeta, unwrapErr := unwrapSearchFileMetadata(metadata)
		if unwrapErr != nil {
			return nil, unwrapErr
		}

		records = append(records, fileMeta)
	}

	return records, nil
}

func filterExactFileNameMatches(records []*ajson.Node, wantedName string) ([]*ajson.Node, error) {
	filtered := make([]*ajson.Node, 0, len(records))

	for _, record := range records {
		keep, err := isExactActiveFileNameMatch(record, wantedName)
		if err != nil {
			return nil, err
		}

		if keep {
			filtered = append(filtered, record)
		}
	}

	return filtered, nil
}

func isExactActiveFileNameMatch(node *ajson.Node, wantedName string) (bool, error) {
	isFile, err := isFileMetadataTag(node)
	if err != nil || !isFile {
		return false, err
	}

	name, err := jsonquery.New(node).StringRequired("name")
	if err != nil {
		return false, err
	}

	return name == wantedName, nil
}

func unwrapSearchFileMetadata(node *ajson.Node) (*ajson.Node, error) {
	tag, err := jsonquery.New(node).StringOptional(".tag")
	if err != nil {
		return nil, err
	}

	if tag != nil && *tag == "metadata" {
		return jsonquery.New(node).ObjectRequired("metadata")
	}

	return node, nil
}
