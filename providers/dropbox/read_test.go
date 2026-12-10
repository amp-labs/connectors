package dropbox

import (
	"net/http"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestRead(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseFilesFirstPage := testutils.DataFromFile(t, "read/files-first-page.json")
	responseFilesLastPage := testutils.DataFromFile(t, "read/files-last-page.json")
	responseSharedFolders := testutils.DataFromFile(t, "read/shared-folders.json")
	responseSharedFoldersPaged := testutils.DataFromFile(t, "read/shared-folders-paged.json")
	responseSharedLinks := testutils.DataFromFile(t, "read/shared-links-page.json")
	responseFileRequestsContinue := testutils.DataFromFile(t, "read/file-requests-continue.json")
	responseFilesTimeFilter := testutils.DataFromFile(t, "read/files-time-filter.json")

	since := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []testconn.TestCaseRead{
		{
			Name:         "Read object must be included",
			Input:        common.ReadParams{Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.ReadParams{ObjectName: objectFiles},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:         "Unknown object is not supported",
			Input:        common.ReadParams{ObjectName: "search", Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name: "Files Since Until filter on server_modified",
			Input: common.ReadParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name"),
				Since:      since,
				Until:      until,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/list_folder"),
					mockcond.Body(`{"limit":100,"path":"","recursive":false}`),
				},
				Then: mockserver.Response(http.StatusOK, responseFilesTimeFilter),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Id:     "id:new",
					Fields: map[string]any{"name": "new.txt"},
					Raw:    map[string]any{".tag": "file"},
				}, {
					Id:     "id:folder1",
					Fields: map[string]any{"name": "Photos"},
					Raw:    map[string]any{".tag": "folder"},
				}},
				Done: true,
			},
		},
		{
			Name: "List folder root posts path and limit",
			Input: common.ReadParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name", "server_modified"),
				PageSize:   50,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/list_folder"),
					mockcond.Body(`{"limit":50,"path":"","recursive":false}`),
				},
				Then: mockserver.Response(http.StatusOK, responseFilesFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id: "id:abc123",
					Fields: map[string]any{
						"name":            "notes.txt",
						"server_modified": "2024-06-01T12:00:00Z",
					},
					Raw: map[string]any{".tag": "file"},
				}},
				NextPage: "cursor-page-2",
				Done:     false,
			},
		},
		{
			Name: "List folder continue sends cursor only",
			Input: common.ReadParams{
				ObjectName: objectFiles,
				Fields:     connectors.Fields("name"),
				NextPage:   "cursor-page-2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/files/list_folder/continue"),
					mockcond.Body(`{"cursor":"cursor-page-2"}`),
				},
				Then: mockserver.Response(http.StatusOK, responseFilesLastPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:folder1",
					Fields: map[string]any{"name": "Photos"},
					Raw:    map[string]any{".tag": "folder"},
				}},
				NextPage: "",
				Done:     true,
			},
		},
		{
			Name: "Shared links first page does not send limit",
			Input: common.ReadParams{
				ObjectName: objectSharedLinks,
				Fields:     connectors.Fields("name", "url"),
				PageSize:   50,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/sharing/list_shared_links"),
					mockcond.Body(`{}`),
				},
				Then: mockserver.Response(http.StatusOK, responseSharedLinks),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:link1",
					Fields: map[string]any{"name": "report.pdf", "url": "https://www.dropbox.com/s/abc/report.pdf"},
					Raw:    map[string]any{".tag": "file"},
				}},
				NextPage: "shared-links-cursor-2",
				Done:     false,
			},
		},
		{
			Name: "Shared links continue re-posts list_shared_links with cursor",
			Input: common.ReadParams{
				ObjectName: objectSharedLinks,
				Fields:     connectors.Fields("name"),
				NextPage:   "shared-links-cursor-2",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/sharing/list_shared_links"),
					mockcond.Body(`{"cursor":"shared-links-cursor-2"}`),
				},
				Then: mockserver.Response(http.StatusOK, []byte(`{"has_more":false,"links":[{"id":"id:link2","name":"other.pdf"}]}`)),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "id:link2",
					Fields: map[string]any{"name": "other.pdf"},
					Raw:    map[string]any{"id": "id:link2", "name": "other.pdf"},
				}},
				Done: true,
			},
		},
		{
			Name: "File requests continue uses list/continue not continue_v2",
			Input: common.ReadParams{
				ObjectName: objectFileRequests,
				Fields:     connectors.Fields("title"),
				NextPage:   "fr-cursor-1",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/file_requests/list/continue"),
					mockcond.Body(`{"cursor":"fr-cursor-1"}`),
				},
				Then: mockserver.Response(http.StatusOK, responseFileRequestsContinue),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "fr-2",
					Fields: map[string]any{"title": "Upload receipts"},
					Raw:    map[string]any{"is_open": true},
				}},
				Done: true,
			},
		},
		{
			Name: "Shared folders continue when cursor present without has_more",
			Input: common.ReadParams{
				ObjectName: objectSharedFolders,
				Fields:     connectors.Fields("name"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/sharing/list_folders"),
					mockcond.Body(`{"limit":100}`),
				},
				Then: mockserver.Response(http.StatusOK, responseSharedFoldersPaged),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id:     "84528196421",
					Fields: map[string]any{"name": "Team Share"},
					Raw:    map[string]any{"name": "Team Share"},
				}},
				NextPage: "shared-folders-cursor-2",
				Done:     false,
			},
		},
		{
			Name: "Shared folders use shared_folder_id as record id",
			Input: common.ReadParams{
				ObjectName: objectSharedFolders,
				Fields:     connectors.Fields("name", "time_invited"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/2/sharing/list_folders"),
					mockcond.Body(`{"limit":100}`),
				},
				Then: mockserver.Response(http.StatusOK, responseSharedFolders),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Id: "84528196421",
					Fields: map[string]any{
						"name":         "Team Share",
						"time_invited": "2024-03-10T08:30:00Z",
					},
					Raw: map[string]any{"name": "Team Share"},
				}},
				Done: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
