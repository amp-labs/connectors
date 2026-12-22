// Package search implements files Search for Dropbox. Product documentation for this
// provider is gated; the comments here describe provider-specific lookup rules because
// Dropbox does not expose a single uniform "search" API for files.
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
	"github.com/amp-labs/connectors/providers/dropbox/internal/core"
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
	base *core.Base
}

// NewStrategy constructs a search Strategy backed by the Dropbox connector base.
func NewStrategy(base *core.Base) *Strategy {
	return &Strategy{base: base}
}

// Search looks up files by ID, path, or name within a parent folder.
//
// Only the files object is searchable. Raw filters are not supported; use eq field
// filters as described below. Unsupported operators, unknown fields, or invalid
// combinations return [ErrInvalidSearchFilter], [ErrUnsupportedSearchField], or
// related errors from filter resolution.
//
// Supported search criteria (eq only):
//
//   - id — Resolve a single file by Dropbox file id (e.g. id:abc123).
//   - path_display or path_lower (alone) — Resolve a single file by full account path.
//   - name and path — Find files by exact file name under a folder; path is the parent
//     folder (use "" for the account root). Unlike id/path lookup, this can return
//     multiple rows when several active files share the same name in that folder.
//
// Filters cannot be mixed across those modes (for example, id cannot be combined with
// name, and path_display cannot be combined with folder path).
//
// Search behavior:
//
// Id and path criteria use Dropbox metadata lookup: one API call resolves at most one
// metadata object. Missing paths, folders, or non-file tags yield an empty result set
// (Done true, zero rows), not an error. Name criteria use Dropbox's fuzzy search_v2 and
// then narrow matches to active files whose name exactly equals the filter.
//
// Name search pagination uses NextPage cursors from search_v2. Each continuation
// request must repeat the same name and path filters; only the cursor changes.
//
// Implementation details:
//
//   - Id and path: POST /2/files/get_metadata with path set to the id or path value.
//   - Name: POST /2/files/search_v2 with query=name, options.path=folder, filename_only,
//     and file_status=active; further pages POST /2/files/search/continue_v2 with cursor.
//   - search_v2 responses unwrap MetadataV2 (.tag metadata) before field mapping.
//
// See the Dropbox API documentation:
//   - https://docs.dropboxapi.com/dropbox-api/api-reference/user-endpoints/files-get_metadata
//   - https://docs.dropboxapi.com/dropbox-api/api-reference/user-endpoints/files-search-v-2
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

// searchFileByMetadataPath performs an exact path lookup via get_metadata.
//
// The path argument is either a Dropbox file id or a full path_display/path_lower value.
// Dropbox returns metadata for that single path, so this flow returns at most one file
// row—the specific file the caller asked for—or zero rows when nothing matches, the path
// is missing, or metadata describes a folder. This is not a multi-match search; use
// searchFilesByName when multiple files with the same name in a folder may match.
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

// searchFilesByName runs search_v2 under folderPath and keeps exact file-name matches.
// Multiple active files with the same name in one folder can appear in the result set;
// use NextPage to fetch additional search_v2 pages when has_more is true.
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

// searchFilesContinue fetches the next search_v2 page. params must still include the
// same name and path filters as the initial name search so results stay consistent.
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

	if httpErr, ok := errors.AsType[*common.HTTPError](err); ok {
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
