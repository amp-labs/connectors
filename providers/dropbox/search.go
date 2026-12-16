package dropbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

const (
	filesGetMetadataPath       = "/2/files/get_metadata"
	filesSearchV2Path          = "/2/files/search_v2"
	filesSearchContinueV2Path  = "/2/files/search/continue_v2"
	searchFieldName            = "name"
	searchFieldPathDisplay     = "path_display"
	searchFieldPathLower       = "path_lower"
	searchFieldFolderPath      = "path"
)

var (
	errUnsupportedSearchOperator = errors.New("unsupported search operator")
	errUnsupportedSearchField    = errors.New("field is not supported in search filter")
	errInvalidSearchFilter       = errors.New("invalid search filter")
	errUnsupportedFilterMix      = errors.New("unsupported combination of search filters")
)

// Search looks up files by id, full path, or file name within a folder.
//
// Supported filters (eq only; multiple filters are AND-joined where noted):
//   - id — POST /2/files/get_metadata with that id (e.g. id:abc); only .tag=file is returned.
//   - path_display or path_lower (alone) — exact path via get_metadata; only .tag=file is returned.
//   - name plus path — scopes a search_v2 query under path (use "" for root), then keeps only
//     active files whose name exactly equals the filter (search_v2 itself is fuzzy).
//
// Pagination uses search_v2 cursors via NextPage (search/continue_v2).
//
// https://docs.dropboxapi.com/dropbox-api/api-reference/user-endpoints/files-get_metadata
// https://docs.dropboxapi.com/dropbox-api/api-reference/user-endpoints/files-search-v-2
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.ObjectName != objectFiles {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: raw filters are not supported", common.ErrInvalidRawFilter)
	}

	if params.NextPage != "" {
		return c.searchFilesContinue(ctx, params)
	}

	criteria, err := resolveFileSearchFilters(params.Filter)
	if err != nil {
		return nil, err
	}

	switch {
	case criteria.id != "":
		return c.searchFileByMetadataPath(ctx, params, criteria.id)
	case criteria.filePath != "":
		return c.searchFileByMetadataPath(ctx, params, criteria.filePath)
	case criteria.name != "":
		return c.searchFilesByName(ctx, params, criteria.name, criteria.folderPath)
	default:
		return nil, errInvalidSearchFilter
	}
}

type fileSearchCriteria struct {
	id         string
	name       string
	filePath   string
	folderPath string
}

func resolveFileSearchFilters(filter common.SearchFilter) (fileSearchCriteria, error) {
	var criteria fileSearchCriteria

	seen := make(map[string]bool, len(filter.FieldFilters))

	for _, fieldFilter := range filter.FieldFilters {
		if err := accumulateFileSearchFilter(&criteria, seen, fieldFilter); err != nil {
			return fileSearchCriteria{}, err
		}
	}

	return validateFileSearchCriteria(criteria, seen)
}

func accumulateFileSearchFilter(
	criteria *fileSearchCriteria, seen map[string]bool, fieldFilter common.FieldFilter,
) error {
	if fieldFilter.Operator != common.FilterOperatorEQ {
		return fmt.Errorf("%w: %q", errUnsupportedSearchOperator, fieldFilter.Operator)
	}

	if seen[fieldFilter.FieldName] {
		return fmt.Errorf(
			"%w: field %q appears more than once",
			errInvalidSearchFilter,
			fieldFilter.FieldName,
		)
	}

	seen[fieldFilter.FieldName] = true

	value, err := common.AssertType[string](fieldFilter.Value)
	if err != nil {
		return fmt.Errorf("%w: field %q: %w", errInvalidSearchFilter, fieldFilter.FieldName, err)
	}

	return applyFileSearchFieldValue(criteria, fieldFilter.FieldName, value)
}

func applyFileSearchFieldValue(criteria *fileSearchCriteria, fieldName, value string) error {
	switch fieldName {
	case "id":
		return applyFileSearchID(criteria, value)
	case searchFieldName:
		return applyFileSearchName(criteria, value)
	case searchFieldPathDisplay, searchFieldPathLower:
		return applyFileSearchPath(criteria, fieldName, value)
	case searchFieldFolderPath:
		criteria.folderPath = value

		return nil
	default:
		return fmt.Errorf("%w: %q", errUnsupportedSearchField, fieldName)
	}
}

func applyFileSearchID(criteria *fileSearchCriteria, value string) error {
	criteria.id = strings.TrimSpace(value)
	if criteria.id == "" {
		return fmt.Errorf("%w: id is empty", errInvalidSearchFilter)
	}

	return nil
}

func applyFileSearchName(criteria *fileSearchCriteria, value string) error {
	criteria.name = strings.TrimSpace(value)
	if criteria.name == "" {
		return fmt.Errorf("%w: name is empty", errInvalidSearchFilter)
	}

	return nil
}

func applyFileSearchPath(criteria *fileSearchCriteria, fieldName, value string) error {
	path := strings.TrimSpace(value)
	if path == "" {
		return fmt.Errorf("%w: %s is empty", errInvalidSearchFilter, fieldName)
	}

	if criteria.filePath != "" && criteria.filePath != path {
		return fmt.Errorf("%w: path_display and path_lower conflict", errUnsupportedFilterMix)
	}

	criteria.filePath = path

	return nil
}

func validateFileSearchCriteria(criteria fileSearchCriteria, seen map[string]bool) (fileSearchCriteria, error) {
	if criteria.id != "" {
		if len(seen) > 1 {
			return fileSearchCriteria{}, fmt.Errorf("%w: id cannot be combined with other filters", errUnsupportedFilterMix)
		}

		return criteria, nil
	}

	if criteria.filePath != "" {
		if criteria.name != "" || seen[searchFieldFolderPath] {
			return fileSearchCriteria{}, fmt.Errorf(
				"%w: path lookup cannot include name or folder path",
				errUnsupportedFilterMix,
			)
		}

		return criteria, nil
	}

	if criteria.name != "" {
		if !seen[searchFieldFolderPath] {
			return fileSearchCriteria{}, fmt.Errorf(
				"%w: name search requires folder path filter %q (use empty string for root)",
				errInvalidSearchFilter,
				searchFieldFolderPath,
			)
		}

		return criteria, nil
	}

	if seen[searchFieldFolderPath] {
		return fileSearchCriteria{}, fmt.Errorf("%w: folder path alone is not a lookup", errInvalidSearchFilter)
	}

	return fileSearchCriteria{}, errInvalidSearchFilter
}

func (c *Connector) searchFileByMetadataPath(
	ctx context.Context, params *common.SearchParams, path string,
) (*common.SearchResult, error) {
	resp, err := c.postRPC(ctx, filesGetMetadataPath, map[string]any{
		"path":               path,
		"include_media_info": false,
	})
	if err != nil {
		if isFileLookupNotFound(err) {
			return emptySearchResult(), nil
		}

		return nil, err
	}

	if resp.Code == http.StatusNotFound {
		return emptySearchResult(), nil
	}

	return common.ParseResult(
		resp,
		singleActiveFileMetadataRecords,
		func(*ajson.Node) (string, error) { return "", nil },
		readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField("id")),
		params.Fields,
	)
}

func (c *Connector) searchFilesByName(
	ctx context.Context, params *common.SearchParams, name, folderPath string,
) (*common.SearchResult, error) {
	limit := readhelper.PageSizeWithDefault(common.ReadParams{PageSize: int(params.Limit)}, defaultPageSize)

	resp, err := c.postRPC(ctx, filesSearchV2Path, map[string]any{
		"query": name,
		"options": map[string]any{
			"path":          folderPath,
			"max_results":   limit,
			"file_status":   "active",
			"filename_only": true,
		},
	})
	if err != nil {
		return nil, err
	}

	return parseFileSearchList(params, resp)
}

func (c *Connector) searchFilesContinue(
	ctx context.Context, params *common.SearchParams,
) (*common.SearchResult, error) {
	resp, err := c.postRPC(ctx, filesSearchContinueV2Path, map[string]any{
		"cursor": params.NextPage.String(),
	})
	if err != nil {
		return nil, err
	}

	return parseFileSearchList(params, resp)
}

func parseFileSearchList(params *common.SearchParams, resp *common.JSONHTTPResponse) (*common.SearchResult, error) {
	wantedName := fileSearchNameFromParams(params)

	recordsFunc := searchMatchMetadataRecordsExactFileName(wantedName)
	if wantedName == "" {
		recordsFunc = extractSearchMatchMetadata
	}

	return common.ParseResult(
		resp,
		recordsFunc,
		nextDropboxCursor,
		readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField("id")),
		params.Fields,
	)
}

func fileSearchNameFromParams(params *common.SearchParams) string {
	criteria, err := resolveFileSearchFilters(params.Filter)
	if err != nil {
		return ""
	}

	return criteria.name
}

func (c *Connector) postRPC(ctx context.Context, path string, body map[string]any) (*common.JSONHTTPResponse, error) {
	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	return c.JSONHTTPClient().Post(ctx, url.String(), body)
}

func isFileLookupNotFound(err error) bool {
	if errors.Is(err, common.ErrNotFound) {
		return true
	}

	var httpErr *common.HTTPError
	if errors.As(err, &httpErr) {
		if httpErr.Status == http.StatusNotFound {
			return true
		}

		// get_metadata returns 409 path/not_found when the id or path does not exist.
		if httpErr.Status == http.StatusConflict && strings.Contains(err.Error(), "path/not_found") {
			return true
		}
	}

	return strings.Contains(err.Error(), "path/not_found")
}

func emptySearchResult() *common.SearchResult {
	return &common.SearchResult{
		Rows: 0,
		Data: []common.ReadResultRow{},
		Done: true,
	}
}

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

// unwrapSearchFileMetadata normalizes search_v2 match metadata.
// Live responses may use a MetadataV2 wrapper ({".tag":"metadata","metadata":{...}})
// instead of a bare FileMetadata/FolderMetadata object.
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
