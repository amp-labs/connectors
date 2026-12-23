package search

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/dropbox/internal/core"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func testEqFileSearch(fieldValues ...any) common.SearchFilter {
	filters := make([]common.FieldFilter, 0, len(fieldValues)/2)

	for index := 0; index < len(fieldValues); index += 2 {
		filters = append(filters, common.FieldFilter{
			FieldName: fieldValues[index].(string), //nolint:forcetypeassert
			Operator:  common.FilterOperatorEQ,
			Value:     fieldValues[index+1],
		})
	}

	return common.SearchFilter{FieldFilters: filters}
}

func testFilesGetMetadataBody(path string) string {
	return fmt.Sprintf(`{"include_media_info":false,"path":%q}`, path)
}

func testFilesSearchV2Body(query, folderPath string, maxResults int) string {
	return fmt.Sprintf(
		`{"options":{"file_status":"active","filename_only":true,"max_results":%d,"path":%q},"query":%q}`,
		maxResults,
		folderPath,
		query,
	)
}

func testFilesSearchContinueBody(cursor string) string {
	return fmt.Sprintf(`{"cursor":%q}`, cursor)
}

func TestSearch(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseMetadata := testutils.DataFromFile(t, "search/get-metadata-file.json")
	responseMetadataFolder := testutils.DataFromFile(t, "search/get-metadata-folder.json")
	responseSearchFirst := testutils.DataFromFile(t, "search/search-v2-first-page.json")
	responseSearchLast := testutils.DataFromFile(t, "search/search-v2-last-page.json")
	responseSearchNoisy := testutils.DataFromFile(t, "search/search-v2-noisy-page.json")

	tests := []testconn.TestCaseSearch{
		{
			Name: "Only files are searchable",
			Input: common.SearchParams{
				ObjectName: "file_requests",
				Fields:     connectors.Fields("id"),
				Filter:     testEqFileSearch("id", "id:abc"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Raw filters are rejected",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{Type: "dropbox", Filter: "query"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Search by id uses get_metadata",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id", "name"),
				Filter:     testEqFileSearch("id", "id:abc123"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
					mockcond.Body(testFilesGetMetadataBody("id:abc123")),
				},
				Then: mockserver.Response(http.StatusOK, responseMetadata),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:abc123",
					Fields: map[string]any{"id": "id:abc123", "name": "notes.txt"},
					Raw:    map[string]any{".tag": "file"},
				}},
				Done: true,
			},
		},
		{
			Name: "Search by path_display uses get_metadata",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("name"),
				Filter:     testEqFileSearch("path_display", "/notes.txt"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
					mockcond.Body(testFilesGetMetadataBody("/notes.txt")),
				},
				Then: mockserver.Response(http.StatusOK, responseMetadata),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:abc123",
					Fields: map[string]any{"name": "notes.txt"},
					Raw:    map[string]any{".tag": "file"},
				}},
				Done: true,
			},
		},
		{
			Name: "Search by id ignores folder metadata",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id", "name"),
				Filter:     testEqFileSearch("id", "id:folder123"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
					mockcond.Body(testFilesGetMetadataBody("id:folder123")),
				},
				Then: mockserver.Response(http.StatusOK, responseMetadataFolder),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Search by name requires folder path",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("name"),
				Filter:     testEqFileSearch("name", "notes.txt"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchFilter},
		},
		{
			Name: "Search by name in folder uses search_v2",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id", "name"),
				Filter:     testEqFileSearch("name", "notes.txt", "path", "/Documents"),
				Limit:      50,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search_v2"),
					mockcond.Body(testFilesSearchV2Body("notes.txt", "/Documents", 50)),
				},
				Then: mockserver.Response(http.StatusOK, responseSearchFirst),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:find1",
					Fields: map[string]any{"id": "id:find1", "name": "notes.txt"},
					Raw:    map[string]any{".tag": "file"},
				}},
				NextPage: "search-cursor-2",
				Done:     false,
			},
		},
		{
			Name: "Search by name keeps only exact active file matches",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id", "name"),
				Filter:     testEqFileSearch("name", "notes.txt", "path", "/Documents"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search_v2"),
					mockcond.Body(testFilesSearchV2Body("notes.txt", "/Documents", 100)),
				},
				Then: mockserver.Response(http.StatusOK, responseSearchNoisy),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.SearchResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:find1",
					Fields: map[string]any{"id": "id:find1", "name": "notes.txt"},
					Raw:    map[string]any{".tag": "file"},
				}},
				Done: true,
			},
		},
		{
			Name: "Search continue uses search/continue_v2",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("name"),
				Filter:     testEqFileSearch("name", "notes.txt", "path", ""),
				NextPage:   "search-cursor-2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search/continue_v2"),
					mockcond.Body(testFilesSearchContinueBody("search-cursor-2")),
				},
				Then: mockserver.Response(http.StatusOK, responseSearchLast),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.SearchResult{
				Rows: 0,
				Done: true,
			},
		},
		{
			Name: "Search continue requires name and path filter",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("name"),
				Filter:     testEqFileSearch("id", "id:abc123"),
				NextPage:   "search-cursor-2",
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{ErrInvalidSearchFilter},
		},
		{
			Name: "Missing file returns empty result",
			Input: common.SearchParams{
				ObjectName: filesObject,
				Fields:     connectors.Fields("id"),
				Filter:     testEqFileSearch("id", "id:missing"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
					mockcond.Body(testFilesGetMetadataBody("id:missing")),
				},
				Then: mockserver.Response(http.StatusNotFound),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestStrategy(tt.Server.URL)
			})
		})
	}
}

func constructTestStrategy(serverURL string) (*Strategy, error) {
	base, err := components.Init(providers.Dropbox, common.ConnectorParams{
		Module:              common.ModuleRoot,
		AuthenticatedClient: mockutils.NewClient(),
	}, func(_ common.ConnectorParams, connector *components.Connector) (*core.Base, error) {
		return core.NewBase(connector), nil
	})
	if err != nil {
		return nil, err
	}

	base.SetUnitTestMockServerBaseUrl(serverURL)

	return NewStrategy(base), nil
}
