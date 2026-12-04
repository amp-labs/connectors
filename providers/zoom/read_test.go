package zoom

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

func TestRead(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	errorBadRequest := testutils.DataFromFile(t, "bad-request.json")
	responseUsersFirstPage := testutils.DataFromFile(t, "read/users/1-first-page.json")
	responseUsersSecondPage := testutils.DataFromFile(t, "read/users/2-second-page.json")
	responseArchiveFilesFirstPage := testutils.DataFromFile(t, "read/archive_files/1-first-page.json")
	responseArchiveFilesSecondPage := testutils.DataFromFile(t, "read/archive_files/2-second-page.json")
	responseRecordingsFirstPage := testutils.DataFromFile(t, "read/recordings/1-first-page.json")
	responseRecordingsSecondPage := testutils.DataFromFile(t, "read/recordings/2-second-page.json")
	responseUser2MeetingsFirstPage := testutils.DataFromFile(t, "read/meetings/1-first-page.json")
	responseUser1MeetingInstancesFirstPage := testutils.DataFromFile(t, "read/meeting_instances/user-a/1-first-page.json")
	responseUser2MeetingInstancesFirstPage := testutils.DataFromFile(t, "read/meeting_instances/user-b/1-first-page.json")
	responseUser2MeetingInstancesSecondPage := testutils.DataFromFile(t, "read/meeting_instances/user-b/2-second-page.json")

	tests := []testconn.TestCaseRead{
		{
			Name:         "Read object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.ReadParams{ObjectName: "users"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:         "Unknown objects are not supported",
			Input:        common.ReadParams{ObjectName: "tiger", Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrOperationNotSupportedForObject},
		},
		{
			Name:  "Error response is understood",
			Input: common.ReadParams{ObjectName: "users", Fields: connectors.Fields("id")},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, errorBadRequest),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("error code (4711): " +
					"Invalid access token, does not contain scopes:[device:read:list_zdm_devices:admin"),
			},
		},
		{
			Name: "Read Users first page",
			Input: common.ReadParams{
				ObjectName: "users", Fields: connectors.Fields("id", "email"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/users"),
				Then:  mockserver.Response(http.StatusOK, responseUsersFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    "KDcuGIm1QgePTO8WbOqwIQ",
						"email": "jchill@example.com",
					},
					Raw: map[string]any{
						"id":              "KDcuGIm1QgePTO8WbOqwIQ",
						"email":           "jchill@example.com",
						"user_created_at": "2019-06-01T07:58:03Z",
						"status":          "active",
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/users?next_page_token=8V8HigQkzm2O5r9RUn31D9ZyJHgrmFfbLa2&page_size=300", //nolint:lll
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read Users second page without next page token",
			Input: common.ReadParams{
				ObjectName: "users", Fields: connectors.Fields("id", "email"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/users"),
				Then:  mockserver.Response(http.StatusOK, responseUsersSecondPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    "KfDcuGIdfdlfdQgePTO8WbOqwIQ",
						"email": "alice@test.com",
					},
					Raw: map[string]any{
						"id":       "KfDcuGIdfdlfdQgePTO8WbOqwIQ",
						"email":    "alice@test.com",
						"host_key": "2994fd2849",
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read Archive List first page",
			Input: common.ReadParams{
				ObjectName: "archive_files", Fields: connectors.Fields("id", "topic"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/archive_files"),
				Then:  mockserver.Response(http.StatusOK, responseArchiveFilesFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    float64(553068284),
						"topic": "My Personal Meeting Room",
					},
					Raw: map[string]any{
						"id":                float64(553068284),
						"topic":             "My Personal Meeting Room",
						"timezone":          "Asia/Shanghai",
						"parent_meeting_id": "atsXxhSEQWit9t+U02HXNQ==",
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/archive_files?next_page_token=At6eWnFZ1FB3arCXnRxqHLXKhbDW18yz2i2&page_size=300", //nolint:lll
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read Archive List Next page without next page token",
			Input: common.ReadParams{
				ObjectName: "archive_files", Fields: connectors.Fields("id", "topic"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/archive_files"),
				Then:  mockserver.Response(http.StatusOK, responseArchiveFilesSecondPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    float64(553032284),
						"topic": "My Personal Meeting Room",
					},
					Raw: map[string]any{
						"id":                float64(553032284),
						"topic":             "My Personal Meeting Room",
						"timezone":          "Asia/Shanghai",
						"parent_meeting_id": "atdfasXxhSEQWit9t+U02HXNQ==",
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		// TODO cannot use exact matches for time.Now() in unit test.
		//{
		//	Name: "Read Recordings first page",
		//	Input: common.ReadParams{
		//		ObjectName: "recordings",
		//		Fields:     connectors.Fields("id", "topic"),
		//	},
		//	Server: mockserver.Conditional{
		//		Setup: mockserver.ContentJSON(),
		//		If: mockcond.And{
		//			mockcond.Path("/v2/users/me/recordings"),
		//			mockcond.QueryParam("from", time.Now().AddDate(0, 0, -29).Format("2006-01-02")),
		//			mockcond.QueryParam("to", time.Now().Format("2006-01-02")),
		//		},
		//		Then: mockserver.Response(http.StatusOK, responseRecordingsFirstPage),
		//	}.Server(),
		//	Comparator: testconn.ComparatorSubsetRead,
		//	Expected: &common.ReadResult{
		//		Rows: 1,
		//		Data: []common.ReadResultRow{{
		//			Fields: map[string]any{
		//				"id":    float64(6840331990),
		//				"topic": "My Personal Meeting",
		//			},
		//			Raw: map[string]any{
		//				"id":              float64(6840331990),
		//				"topic":           "My Personal Meeting",
		//				"account_id":      "Cx3wERazSgup7ZWRHQM8-w",
		//				"host_id":         "_0ctZtY0REqWalTmwvrdIw",
		//				"duration":        float64(20),
		//				"recording_count": float64(22),
		//			},
		//		}},
		//		NextPage: common.NextPageToken(testconn.URLTestServer + "/v2/users/me/recordings?" +
		//			"from=" + time.Now().AddDate(0, 0, -29).Format("2006-01-02") + "&next_page_token=Tva2CuIdTgsv8wAnhyAdU3m06Y2HuLQtlh3&page_size=300&to=" + time.Now().Format("2006-01-02")), //nolint:lll
		//		Done: false,
		//	},
		//	ExpectedErrs: nil,
		//},
		{
			Name: "Read Recordings second page without next page token",
			Input: common.ReadParams{
				ObjectName: "recordings", Fields: connectors.Fields("id", "topic"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v2/users/me/recordings"),
				Then:  mockserver.Response(http.StatusOK, responseRecordingsSecondPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    float64(7951442001),
						"topic": "Team Standup Recording",
					},
					Raw: map[string]any{
						"id":              float64(7951442001),
						"topic":           "Team Standup Recording",
						"account_id":      "Dx4xFSbzTgvp8XWSIHN9-x",
						"host_id":         "_1duAuZ1SFrXblUnxwseJx",
						"duration":        float64(45),
						"recording_count": float64(5),
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of Recordings with Since and Until filters",
			Input: common.ReadParams{
				ObjectName: "recordings",
				Fields:     connectors.Fields("id", "topic"),
				Since:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				Until:      time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/users/me/recordings"),
					mockcond.QueryParam("from", "2024-01-01"),
					mockcond.QueryParam("to", "2024-03-31"),
				},
				Then: mockserver.Response(http.StatusOK, responseRecordingsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    float64(6840331990),
						"topic": "My Personal Meeting",
					},
					Raw: map[string]any{
						"id":              float64(6840331990),
						"topic":           "My Personal Meeting",
						"account_id":      "Cx3wERazSgup7ZWRHQM8-w",
						"host_id":         "_0ctZtY0REqWalTmwvrdIw",
						"duration":        float64(20),
						"recording_count": float64(22),
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/users/me/recordings?" +
					"from=2024-01-01&next_page_token=Tva2CuIdTgsv8wAnhyAdU3m06Y2HuLQtlh3&page_size=300&to=2024-03-31",
				Done: false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of Archive Files with Since filter",
			Input: common.ReadParams{
				ObjectName: "archive_files",
				Fields:     connectors.Fields("id", "topic"),
				Since:      time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/archive_files"),
					mockcond.QueryParam("from", "2024-06-01"),
				},
				Then: mockserver.Response(http.StatusOK, responseArchiveFilesFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    float64(553068284),
						"topic": "My Personal Meeting Room",
					},
					Raw: map[string]any{
						"id":                float64(553068284),
						"topic":             "My Personal Meeting Room",
						"timezone":          "Asia/Shanghai",
						"parent_meeting_id": "atsXxhSEQWit9t+U02HXNQ==",
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/archive_files?" +
					"from=2024-06-01&next_page_token=At6eWnFZ1FB3arCXnRxqHLXKhbDW18yz2i2&page_size=300",
				Done: false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Users read does not add time filter params",
			Input: common.ReadParams{
				ObjectName: "users",
				Fields:     connectors.Fields("id", "email"),
				Since:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/users"),
					mockcond.QueryParamsMissing("from"),
					mockcond.QueryParamsMissing("to"),
				},
				Then: mockserver.Response(http.StatusOK, responseUsersFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":    "KDcuGIm1QgePTO8WbOqwIQ",
						"email": "jchill@example.com",
					},
					Raw: map[string]any{
						"id":    "KDcuGIm1QgePTO8WbOqwIQ",
						"email": "jchill@example.com",
					},
				}},
				NextPage: testconn.URLTestServer + "/v2/users?next_page_token=8V8HigQkzm2O5r9RUn31D9ZyJHgrmFfbLa2&page_size=300", //nolint:lll
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read Meetings first page",
			Input: common.ReadParams{
				ObjectName: "meetings",
				Fields:     connectors.Fields("topic"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/users/me/meetings"),
				},
				Then: mockserver.Response(http.StatusOK, responseUser2MeetingsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"topic": "Team Coffee Chat & Trivia"},
					Id:     "86535688426",
					Raw:    map[string]any{"created_at": "2026-10-30T20:04:50Z"},
				}, {
					Fields: map[string]any{"topic": "Virtual Happy Hour"},
					Id:     "84059314795",
					Raw:    map[string]any{"created_at": "2026-10-30T20:05:26Z"},
				}},
				NextPage: testconn.URLTestServer + "/v2/users/me/meetings?next_page_token=i2Gm6qVgwKn5yteiAwgyLVWEOBzA7Pb3TH2&page_size=300",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read all meeting instances first page across all users",
			Input: common.ReadParams{
				ObjectName: "AMPERSAND-all_meeting_instances",
				Fields:     connectors.Fields("id", "topic"),
				Since:      time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC),
				Until:      time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
			},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: mockserver.Cases{{
					If: mockcond.And{
						mockcond.Path("/v2/users"),
						mockcond.QueryParam("page_size", "300"),
						mockcond.QueryParamsMissing("next_page_token"),
					},
					Then: mockserver.Response(http.StatusOK, responseUsersFirstPage),
				}, {
					If: mockcond.And{
						mockcond.Path("/v2/users"),
						mockcond.QueryParam("next_page_token", "8V8HigQkzm2O5r9RUn31D9ZyJHgrmFfbLa2"),
					},
					Then: mockserver.Response(http.StatusOK, responseUsersSecondPage),
				}, {
					If:   mockcond.Path("/v2/report/users/KDcuGIm1QgePTO8WbOqwIQ/meetings"),
					Then: mockserver.Response(http.StatusOK, responseUser1MeetingInstancesFirstPage),
				}, {
					If:   mockcond.Path("/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings"),
					Then: mockserver.Response(http.StatusOK, responseUser2MeetingInstancesFirstPage),
				}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetReadSorted,
			Expected: &common.ReadResult{
				Rows: 3,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": float64(82569841982), "topic": "House of the Dragon (Recurring)"},
					Id:     "g/V6sgFvQcig9IDJRvILLA==",
					Raw:    map[string]any{"start_time": "2026-11-21T04:05:57Z"},
				}, {
					Fields: map[string]any{"id": float64(84059314795), "topic": "Virtual Happy Hour"},
					Id:     "qUtW5820RdGsHSW8wFRdNg==",
					Raw:    map[string]any{"start_time": "2026-11-18T21:05:26Z"},
				}, {
					Fields: map[string]any{"id": float64(86535688426), "topic": "Team Coffee Chat & Trivia"},
					Id:     "tVNZVtmFRySp5hOypDnKvA==",
					Raw:    map[string]any{"start_time": "2026-11-10T20:04:50Z"},
				}},
				NextPage: `[{"context": "KfDcuGIdfdlfdQgePTO8WbOqwIQ", "value": "` + testconn.URLTestServer +
					`/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings?from=2026-11-03&next_page_token=i2Gm6qVgwKn5yteiAwgyLVWEOBzA7Pb3TH2&page_size=300&to=2026-12-02"}]`,
				Done: false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Meeting instances correctly navigates to the next page using aggregate page token",
			Input: common.ReadParams{
				ObjectName: "AMPERSAND-all_meeting_instances",
				Fields:     connectors.Fields("topic"),
				NextPage: `[{"context": "KfDcuGIdfdlfdQgePTO8WbOqwIQ", "value": "` + testconn.URLTestServer +
					`/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings?from=2026-11-03&next_page_token=i2Gm6qVgwKn5yteiAwgyLVWEOBzA7Pb3TH2&page_size=300&to=2026-12-02"}]`,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings"),
					mockcond.QueryParam("from", "2026-11-03"),
					mockcond.QueryParam("next_page_token", "i2Gm6qVgwKn5yteiAwgyLVWEOBzA7Pb3TH2"),
					mockcond.QueryParam("page_size", "300"),
					mockcond.QueryParam("to", "2026-12-02"),
				},
				Then: mockserver.Response(http.StatusOK, responseUser2MeetingInstancesSecondPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetReadSorted,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"topic": "Database Migration & Architecture Sync"},
					Id:     "H9sMhq4HSWyFitQv7808ZA==",
					Raw:    map[string]any{"start_time": "2026-11-25T20:06:17Z"},
				}, {
					Fields: map[string]any{"topic": "Project Alpha: Weekly Status Update"},
					Id:     "Yu+rlhZOT2i+3MLKAYNI6w==",
					Raw:    map[string]any{"start_time": "2026-12-01T21:06:17Z"},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()
			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnector(tt.Server)
			})
		})
	}
}

func TestReadAssociations(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseUserSelf := testutils.DataFromFile(t, "read/users/self.json")
	responseUsersFirstPage := testutils.DataFromFile(t, "read/users/1-first-page.json")
	responseUsersSecondPage := testutils.DataFromFile(t, "read/users/2-second-page.json")
	meetingInstancesA := testutils.DataFromFile(t, "read/meeting_instances/user-a/1-first-page.json")
	meetingInstancesC := testutils.DataFromFile(t, "read/meeting_instances/user-c/1-first-page.json")

	meetingParticipantsFirstPage := testutils.DataFromFile(t, "meeting-associations/participants/1-first-page.json")
	meetingParticipantsLastPage := testutils.DataFromFile(t, "meeting-associations/participants/2-last-page.json")
	meetingTranscript := testutils.DataFromFile(t, "meeting-associations/transcript.json")
	meetingSummary := testutils.DataFromFile(t, "meeting-associations/summary.json")

	errorNoParticipants := testutils.DataFromFile(t, "meeting-associations/participants/error-absent.json")
	errorNoSummary := testutils.DataFromFile(t, "meeting-associations/summary-absent.json")
	errorNoTranscript := testutils.DataFromFile(t, "meeting-associations/transcript-absent.json")

	tests := []testconn.TestCaseRead{
		{
			Name: "Read all meeting instances with associations",
			Input: common.ReadParams{
				ObjectName:        "AMPERSAND-all_meeting_instances",
				Fields:            connectors.Fields("AMPERSAND-userId", "id", "topic"),
				AssociatedObjects: []string{"participants", "transcript", "summary"},
			},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: mockserver.Cases{
					// Users.
					{
						If: mockcond.And{
							mockcond.Path("/v2/users"),
							mockcond.QueryParamsMissing("next_page_token"),
						},
						Then: mockserver.Response(http.StatusOK, responseUsersFirstPage),
					},
					{
						If: mockcond.And{
							mockcond.Path("/v2/users"),
							mockcond.QueryParam("next_page_token", "8V8HigQkzm2O5r9RUn31D9ZyJHgrmFfbLa2"),
						},
						Then: mockserver.Response(http.StatusOK, responseUsersSecondPage),
					},
					// Meeting instances.
					{
						If:   mockcond.Path("/v2/report/users/KDcuGIm1QgePTO8WbOqwIQ/meetings"),
						Then: mockserver.Response(http.StatusOK, meetingInstancesA),
					},
					{
						If:   mockcond.Path("/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings"),
						Then: mockserver.Response(http.StatusOK, meetingInstancesC),
					},
					// Participants.
					{
						If: mockcond.And{
							mockcond.PathRaw("/v2/past_meetings/g%2FV6sgFvQcig9IDJRvILLA%3D%3D/participants"),
							mockcond.QueryParamsMissing("next_page_token"),
						},
						Then: mockserver.Response(http.StatusOK, meetingParticipantsFirstPage),
					}, {
						If: mockcond.And{
							mockcond.PathRaw("/v2/past_meetings/g%2FV6sgFvQcig9IDJRvILLA%3D%3D/participants"),
							mockcond.QueryParam("next_page_token", "q2vW3UIYIvbsdLxb7ETqv4pF2sYFwaVUZO2"),
						},
						Then: mockserver.Response(http.StatusOK, meetingParticipantsLastPage),
					}, {
						If:   mockcond.PathRaw("/v2/past_meetings/0PdhvJVLSjm3Fc%2BJxqAioA%3D%3D/participants"),
						Then: mockserver.Response(http.StatusNotFound, errorNoParticipants),
					},
					// Transcripts.
					{
						If:   mockcond.PathRaw("/v2/meetings/g%2FV6sgFvQcig9IDJRvILLA%3D%3D/transcript"),
						Then: mockserver.Response(http.StatusOK, meetingTranscript),
					}, {
						If:   mockcond.PathRaw("/v2/meetings/0PdhvJVLSjm3Fc%2BJxqAioA%3D%3D/transcript"),
						Then: mockserver.Response(http.StatusNotFound, errorNoTranscript),
					},
					// Summaries.
					{
						If:   mockcond.PathRaw("/v2/meetings/g%2FV6sgFvQcig9IDJRvILLA%3D%3D/meeting_summary"),
						Then: mockserver.Response(http.StatusNotFound, errorNoSummary),
					}, {
						If:   mockcond.PathRaw("/v2/meetings/0PdhvJVLSjm3Fc%2BJxqAioA%3D%3D/meeting_summary"),
						Then: mockserver.Response(http.StatusOK, meetingSummary),
					}},
			}.Server(),
			Comparator: testconn.ComparatorSubsetReadSorted,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"AMPERSAND-userId": "KfDcuGIdfdlfdQgePTO8WbOqwIQ",
						"topic":            "Christmas Greetings",
					},
					Id:  "0PdhvJVLSjm3Fc+JxqAioA==",
					Raw: map[string]any{"start_time": "2026-12-01T23:05:17Z"},
					Associations: map[string][]common.Association{
						"participants": {},
						"transcript":   {},
						"summary": {{
							ObjectId: "0PdhvJVLSjm3Fc+JxqAioA==",
							Raw:      map[string]any{"summary_title": "Christmas greetings and celebration"},
						}},
					},
				}, {
					Fields: map[string]any{
						"AMPERSAND-userId": "KDcuGIm1QgePTO8WbOqwIQ",
						"topic":            "House of the Dragon (Recurring)",
					},
					Id:  "g/V6sgFvQcig9IDJRvILLA==",
					Raw: map[string]any{"start_time": "2026-11-21T04:05:57Z"},
					Associations: map[string][]common.Association{
						"participants": {{
							ObjectId: "16778240",
							Raw:      map[string]any{"name": "Bill Davis"},
						}, {
							ObjectId: "16785408",
							Raw:      map[string]any{"name": "Martina Hyde"},
						}, {
							ObjectId: "16787456",
							Raw:      map[string]any{"name": "Frank Spicer"},
						}, {
							ObjectId: "16789504",
							Raw:      map[string]any{"name": "Timothy Bingham"},
						}, {
							ObjectId: "external_user_2", // third element on first page, globally 3rd.
							Raw:      map[string]any{"name": "Mitchell Bruce"},
						}, {
							ObjectId: "external_user_4", // first element on second page, globally 5th.
							Raw:      map[string]any{"name": "John Williams"},
						}},
						"transcript": {{
							ObjectId: "g/V6sgFvQcig9IDJRvILLA==",
							Raw:      map[string]any{"transcript_created_time": "2025-06-27T13:48:24Z"},
						}},
						"summary": {},
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read self meeting instances with associations",
			Input: common.ReadParams{
				ObjectName:        "meeting_instances",
				Fields:            connectors.Fields("topic"),
				AssociatedObjects: []string{"summary"},
			},
			Server: mockserver.Switch{
				Setup: mockserver.ContentJSON(),
				Cases: mockserver.Cases{
					{
						If:   mockcond.Path("/v2/users/me"),
						Then: mockserver.Response(http.StatusOK, responseUserSelf),
					}, {
						If:   mockcond.Path("/v2/report/users/KfDcuGIdfdlfdQgePTO8WbOqwIQ/meetings"),
						Then: mockserver.Response(http.StatusOK, meetingInstancesC),
					}, {
						If:   mockcond.PathRaw("/v2/meetings/0PdhvJVLSjm3Fc%2BJxqAioA%3D%3D/meeting_summary"),
						Then: mockserver.Response(http.StatusOK, meetingSummary),
					},
				},
			}.Server(),
			Comparator: testconn.ComparatorSubsetReadSorted,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"topic": "Christmas Greetings"},
					Id:     "0PdhvJVLSjm3Fc+JxqAioA==",
					Raw:    map[string]any{"start_time": "2026-12-01T23:05:17Z"},
					Associations: map[string][]common.Association{
						"summary": {{
							ObjectId: "0PdhvJVLSjm3Fc+JxqAioA==",
							Raw:      map[string]any{"summary_title": "Christmas greetings and celebration"},
						}},
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()
			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnector(tt.Server)
			})
		})
	}
}
