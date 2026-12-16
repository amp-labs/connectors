package dropbox

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/dropbox/internal/search"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func eqFileSearch(fieldValues ...any) common.SearchFilter {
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
				ObjectName: objectFileRequests,
				Fields:     connectors.Fields("id"),
				Filter:     eqFileSearch("id", "id:abc"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Raw filters are rejected",
			Input: common.SearchParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id"),
				RawFilter:  &common.RawFilter{Type: "dropbox", Filter: "query"},
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrInvalidRawFilter},
		},
		{
			Name: "Search by id uses get_metadata",
			Input: common.SearchParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id", "name"),
				Filter:     eqFileSearch("id", "id:abc123"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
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
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name"),
				Filter:     eqFileSearch("path_display", "/notes.txt"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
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
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id", "name"),
				Filter:     eqFileSearch("id", "id:folder123"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
				},
				Then: mockserver.Response(http.StatusOK, responseMetadataFolder),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.SearchResult{Rows: 0, Done: true},
		},
		{
			Name: "Search by name requires folder path",
			Input: common.SearchParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name"),
				Filter:     eqFileSearch("name", "notes.txt"),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{search.ErrInvalidSearchFilter},
		},
		{
			Name: "Search by name in folder uses search_v2",
			Input: common.SearchParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id", "name"),
				Filter:     eqFileSearch("name", "notes.txt", "path", "/Documents"),
				Limit:      50,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search_v2"),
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
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id", "name"),
				Filter:     eqFileSearch("name", "notes.txt", "path", "/Documents"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search_v2"),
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
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name"),
				Filter:     eqFileSearch("name", "notes.txt", "path", ""),
				NextPage:   "search-cursor-2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/search/continue_v2"),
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
			Name: "Missing file returns empty result",
			Input: common.SearchParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("id"),
				Filter:     eqFileSearch("id", "id:missing"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/get_metadata"),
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
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
