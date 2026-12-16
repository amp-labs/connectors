package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/components"
)

const (
	filesObject               = "files"
	filesGetMetadataPath      = "/2/files/get_metadata"
	filesSearchV2Path         = "/2/files/search_v2"
	filesSearchContinueV2Path = "/2/files/search/continue_v2"
	searchDefaultPageSize     = 100
)

// Strategy implements Dropbox files search.
type Strategy struct {
	base *components.Connector
}

// NewStrategy constructs a search Strategy backed by the Dropbox connector base.
func NewStrategy(base *components.Connector) *Strategy {
	return &Strategy{base: base}
}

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
func (s *Strategy) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.ObjectName != filesObject {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: raw filters are not supported", common.ErrInvalidRawFilter)
	}

	if params.NextPage != "" {
		return s.searchFilesContinue(ctx, params) // validates name+path filter before continuing.
	}

	criteria, err := resolveFileSearchFilters(params.Filter)
	if err != nil {
		return nil, err
	}

	switch {
	case criteria.id != "":
		return s.searchFileByMetadataPath(ctx, params, criteria.id)
	case criteria.filePath != "":
		return s.searchFileByMetadataPath(ctx, params, criteria.filePath)
	case criteria.name != "":
		return s.searchFilesByName(ctx, params, criteria.name, criteria.folderPath)
	default:
		return nil, ErrInvalidSearchFilter
	}
}

func (s *Strategy) searchFileByMetadataPath(
	ctx context.Context, params *common.SearchParams, path string,
) (*common.SearchResult, error) {
	resp, err := s.postRPC(ctx, filesGetMetadataPath, map[string]any{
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

	return parseMetadataPathSearch(params, resp)
}

func (s *Strategy) searchFilesByName(
	ctx context.Context, params *common.SearchParams, name, folderPath string,
) (*common.SearchResult, error) {
	limit := readhelper.PageSizeWithDefault(
		common.ReadParams{PageSize: int(params.Limit)},
		searchDefaultPageSize,
	)

	resp, err := s.postRPC(ctx, filesSearchV2Path, map[string]any{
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

	return parseFileSearchList(name, params, resp)
}

func (s *Strategy) searchFilesContinue(
	ctx context.Context, params *common.SearchParams,
) (*common.SearchResult, error) {
	wantedName, err := requiredNameSearchFilter(params)
	if err != nil {
		return nil, err
	}

	resp, err := s.postRPC(ctx, filesSearchContinueV2Path, map[string]any{
		"cursor": params.NextPage.String(),
	})
	if err != nil {
		return nil, err
	}

	return parseFileSearchList(wantedName, params, resp)
}

func (s *Strategy) postRPC(ctx context.Context, path string, body map[string]any) (*common.JSONHTTPResponse, error) {
	url, err := urlbuilder.New(s.base.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	return s.base.JSONHTTPClient().Post(ctx, url.String(), body)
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
