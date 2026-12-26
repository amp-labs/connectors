package acculynx

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"gotest.tools/v3/assert"
)

// Spec-shaped: one past status and one current. The sandbox has no workflow
// statuses, so a populated live response has not been observed.
//
//go:embed test/read/job-milestone-current-status.json
var jobMilestoneCurrentStatusResponse []byte

// Captured live from the sandbox (ids replaced): an account without workflow
// statuses answers 200 with an empty array.
//
//go:embed test/read/job-milestone-current-empty.json
var jobMilestoneCurrentEmptyResponse []byte

// expectedCurrentWorkflowStatus is the isCurrent entry of
// job-milestone-current-status.json without its server-clock duration.endDate.
func expectedCurrentWorkflowStatus() map[string]any {
	return map[string]any{
		"id": "31081f76-4a5d-4efd-8bc3-22a1a3fbb83f",
		"_link": "https://api.acculynx.com/api/v2/jobs/job-001/milestones/" +
			"893c971d-4dba-4b95-ae1e-a4ba477b906c/statuses/31081f76-4a5d-4efd-8bc3-22a1a3fbb83f",
		"name":      "Follow Up",
		"duration":  map[string]any{"startDate": "2023-11-10T15:00:00Z"},
		"isCurrent": true,
		"workflowStatus": map[string]any{
			"id":   "40be7484-ece1-4a01-9b4c-2de030d0c841",
			"name": "Follow Up",
		},
	}
}

// workflowStatusServer serves job-001 and job-002 from the jobs list and by id,
// empty custom-field definitions, and each job's milestones/current from
// statusByJob, counting the status calls so tests can assert none were made.
func workflowStatusServer(
	statusByJob map[string]http.HandlerFunc,
	statusCalls *atomic.Int32,
) *httptest.Server {
	cases := []mockserver.Case{
		{
			If: mockcond.And{
				mockcond.MethodGET(),
				mockcond.Path("/api/v2/jobs"),
				mockcond.QueryParam("includes", "initialAppointment"),
			},
			Then: mockserver.Response(http.StatusOK, jobsWithContactsResponse),
		},
		{
			If: mockcond.And{
				mockcond.MethodGET(),
				mockcond.Path("/api/v2/company-settings/custom-fields"),
			},
			Then: mockserver.Response(http.StatusOK, customFieldDefinitionsEmptyResponse),
		},
	}

	for _, jobID := range []string{"job-001", "job-002"} {
		status := statusByJob[jobID]

		cases = append(cases,
			mockserver.Case{
				If:   mockcond.And{mockcond.MethodGET(), mockcond.Path("/api/v2/jobs/" + jobID)},
				Then: mockserver.ResponseString(http.StatusOK, `{"id":"`+jobID+`","currentMilestone":"Prospect"}`),
			},
			mockserver.Case{
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/api/v2/jobs/" + jobID + "/milestones/current"),
					mockcond.QueryParam("includes", "status"),
				},
				Then: func(w http.ResponseWriter, r *http.Request) {
					statusCalls.Add(1)
					status(w, r)
				},
			},
		)
	}

	return mockserver.Switch{
		Setup:   mockserver.ContentJSON(),
		Cases:   cases,
		Default: mockserver.ResponseString(http.StatusInternalServerError, `{"error":"unexpected"}`),
	}.Server()
}

type workflowStatusCase struct {
	name        string
	fields      []string
	statusByJob map[string]http.HandlerFunc
	wantCalls   int32
	// want maps job id to the expected AMPERSAND-currentMilestoneStatus; a job
	// missing from the map must not carry either virtual field.
	want map[string]any
}

func workflowStatusCases() []workflowStatusCase {
	found := mockserver.Response(http.StatusOK, jobMilestoneCurrentStatusResponse)
	empty := mockserver.Response(http.StatusOK, jobMilestoneCurrentEmptyResponse)
	notFound := mockserver.ResponseString(http.StatusNotFound, `{"title":"Unable to find the requested job","status":404}`)

	return []workflowStatusCase{
		{
			name:        "status selected: the current entry, or null for a job without one",
			fields:      []string{"id", fieldMilestoneStatus},
			statusByJob: map[string]http.HandlerFunc{"job-001": found, "job-002": empty},
			wantCalls:   2,
			want:        map[string]any{"job-001": expectedCurrentWorkflowStatus(), "job-002": nil},
		},
		{
			name:        "status selected in lowercase",
			fields:      []string{"id", "ampersand-currentmilestonestatus"},
			statusByJob: map[string]http.HandlerFunc{"job-001": found, "job-002": empty},
			wantCalls:   2,
			want:        map[string]any{"job-001": expectedCurrentWorkflowStatus(), "job-002": nil},
		},
		{
			name:        "only name selected",
			fields:      []string{"id", fieldMilestoneStatusName},
			statusByJob: map[string]http.HandlerFunc{"job-001": found, "job-002": empty},
			wantCalls:   2,
			want:        map[string]any{"job-001": expectedCurrentWorkflowStatus(), "job-002": nil},
		},
		{
			name:        "both selected: still one call per job",
			fields:      []string{"id", fieldMilestoneStatus, fieldMilestoneStatusName},
			statusByJob: map[string]http.HandlerFunc{"job-001": found, "job-002": empty},
			wantCalls:   2,
			want:        map[string]any{"job-001": expectedCurrentWorkflowStatus(), "job-002": nil},
		},
		{
			name:        "not selected: no status calls and no field",
			fields:      []string{"id", "currentMilestone"},
			statusByJob: map[string]http.HandlerFunc{"job-001": found, "job-002": found},
			wantCalls:   0,
			want:        map[string]any{},
		},
		{
			name:        "404 leaves that job without the field and the rest succeeds",
			fields:      []string{"id", fieldMilestoneStatus},
			statusByJob: map[string]http.HandlerFunc{"job-001": notFound, "job-002": found},
			wantCalls:   2,
			want:        map[string]any{"job-002": expectedCurrentWorkflowStatus()},
		},
	}
}

// assertMilestoneStatus checks both virtual fields: Raw carries both whenever
// the status was fetched, Fields carries only the selected ones (Read
// lowercases the key, GetRecordsByIds keeps the caller's spelling).
func assertMilestoneStatus(t *testing.T, row common.ReadResultRow, fields []string, want map[string]any) {
	t.Helper()

	status, wantSet := want[row.Id]

	var wantName any
	if status != nil {
		wantName = status.(map[string]any)["name"] //nolint:forcetypeassert
	}

	for name, wantValue := range map[string]any{fieldMilestoneStatus: status, fieldMilestoneStatusName: wantName} {
		gotRaw, rawSet := row.Raw[name]
		assert.Equal(t, rawSet, wantSet, "Raw %s presence for %s", name, row.Id)
		assert.DeepEqual(t, gotRaw, wantValue)

		gotFields, fieldsSet := fieldByName(row.Fields, name)
		assert.Equal(t, fieldsSet, wantSet && hasField(fields, name), "Fields %s presence for %s", name, row.Id)

		if fieldsSet {
			assert.DeepEqual(t, gotFields, wantValue)
		}
	}
}

func fieldByName(fields map[string]any, name string) (any, bool) {
	for key, value := range fields {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}

	return nil, false
}

func TestReadJobsCurrentWorkflowStatus(t *testing.T) {
	t.Parallel()

	for _, tt := range workflowStatusCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			srv := workflowStatusServer(tt.statusByJob, &calls)
			defer srv.Close()

			conn, err := constructTestReadConnector(srv.URL)
			assert.NilError(t, err)

			res, err := conn.Read(context.Background(), common.ReadParams{
				ObjectName: objectJobs,
				Fields:     connectors.Fields(tt.fields...),
			})
			assert.NilError(t, err)
			assert.Equal(t, len(res.Data), 2)
			assert.Equal(t, calls.Load(), tt.wantCalls)

			for _, row := range res.Data {
				assertMilestoneStatus(t, row, tt.fields, tt.want)
			}
		})
	}
}

func TestGetRecordsByIdsJobsCurrentWorkflowStatus(t *testing.T) {
	t.Parallel()

	for _, tt := range workflowStatusCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			srv := workflowStatusServer(tt.statusByJob, &calls)
			defer srv.Close()

			conn, err := constructTestReadConnector(srv.URL)
			assert.NilError(t, err)

			res, err := conn.GetRecordsByIds(context.Background(), objectJobs,
				[]string{"job-001", "job-002"}, tt.fields, nil)
			assert.NilError(t, err)
			assert.Equal(t, len(res.Rows), 2)
			assert.Equal(t, calls.Load(), tt.wantCalls)

			for _, row := range res.Rows {
				assertMilestoneStatus(t, row, tt.fields, tt.want)
			}
		})
	}
}

// When a custom field is also selected, Fields is built from a clone of Raw;
// the status must land in both.
func TestGetRecordsByIdsJobsMilestoneStatusWithCustomField(t *testing.T) {
	t.Parallel()

	srv := mockserver.Switch{
		Setup: mockserver.ContentJSON(),
		Cases: []mockserver.Case{
			{
				If:   mockcond.And{mockcond.MethodGET(), mockcond.Path("/api/v2/jobs/job-001")},
				Then: mockserver.ResponseString(http.StatusOK, `{"id":"job-001"}`),
			},
			{
				If: mockcond.And{mockcond.MethodGET(), mockcond.Path("/api/v2/jobs/job-001/custom-fields")},
				Then: mockserver.ResponseString(http.StatusOK,
					`{"count":1,"pageStartIndex":0,"items":[`+
						`{"id":"cf-1","label":"Appointment Outcome","fieldType":"Text","values":["Sold"]}]}`),
			},
			{
				If: mockcond.And{
					mockcond.MethodGET(),
					mockcond.Path("/api/v2/jobs/job-001/milestones/current"),
					mockcond.QueryParam("includes", "status"),
				},
				Then: mockserver.Response(http.StatusOK, jobMilestoneCurrentStatusResponse),
			},
		},
		Default: mockserver.ResponseString(http.StatusInternalServerError, `{"error":"unexpected"}`),
	}.Server()
	defer srv.Close()

	conn, err := constructTestReadConnector(srv.URL)
	assert.NilError(t, err)

	fields := []string{"id", "appointment_outcome", fieldMilestoneStatus, fieldMilestoneStatusName}

	res, err := conn.GetRecordsByIds(context.Background(), objectJobs, []string{"job-001"}, fields, nil)
	assert.NilError(t, err)
	assert.Equal(t, len(res.Rows), 1)
	assert.Equal(t, res.Rows[0].Fields["appointment_outcome"], "Sold")
	assertMilestoneStatus(t, res.Rows[0], fields, map[string]any{"job-001": expectedCurrentWorkflowStatus()})
}

// statusChangedEvent is a job.milestone.status.current_changed delivery for jobID,
// shaped like a production payload, carrying the status of
// job-milestone-current-status.json under the given name.
func statusChangedEvent(t *testing.T, jobID, eventTime, name string) SubscriptionEvent {
	t.Helper()

	milestone := "https://api.acculynx.com/api/v2/jobs/" + jobID + "/milestones/893c971d-4dba-4b95-ae1e-a4ba477b906c"

	var event SubscriptionEvent

	assert.NilError(t, json.Unmarshal([]byte(`{
		"topicName": "job.milestone.status.current_changed",
		"eventDateTime": "`+eventTime+`",
		"event": {"job": {"id": "`+jobID+`", "milestone": {"id": "893c971d-4dba-4b95-ae1e-a4ba477b906c",
			"_link": "`+milestone+`",
			"status": {
				"id": "31081f76-4a5d-4efd-8bc3-22a1a3fbb83f",
				"_link": "`+milestone+`/status/31081f76-4a5d-4efd-8bc3-22a1a3fbb83f",
				"name": "`+name+`",
				"date": "2023-11-10T15:00:00Z",
				"changedBy": {"id": "user-1"},
				"workflowStatus": {"id": "40be7484-ece1-4a01-9b4c-2de030d0c841", "name": "Follow Up"}
			}}}}
	}`), &event))

	return event
}

// A job whose events include a status change takes its status from the event,
// and it equals what GET .../milestones/current would have given. Other jobs
// still fetch it.
func TestGetRecordsByIdsFromEventsMilestoneStatus(t *testing.T) {
	t.Parallel()

	found := mockserver.Response(http.StatusOK, jobMilestoneCurrentStatusResponse)
	jobUpdated := SubscriptionEvent{
		"topicName": "job_updated",
		"event":     map[string]any{"job": map[string]any{"id": "job-002"}},
	}

	var calls atomic.Int32

	srv := workflowStatusServer(map[string]http.HandlerFunc{"job-001": found, "job-002": found}, &calls)
	defer srv.Close()

	conn, err := constructTestReadConnector(srv.URL)
	assert.NilError(t, err)

	fields := []string{"id", fieldMilestoneStatus, fieldMilestoneStatusName}
	events := map[string][]common.SubscriptionEvent{
		"job-001": {statusChangedEvent(t, "job-001", "2026-11-10T15:00:00.123Z", "Follow Up")},
		"job-002": {jobUpdated},
	}

	res, err := conn.GetRecordsByIdsFromEvents(context.Background(), objectJobs,
		[]string{"job-001", "job-002"}, fields, nil, events)
	assert.NilError(t, err)
	assert.Equal(t, len(res.Rows), 2)
	assert.Equal(t, calls.Load(), int32(1), "only job-002 fetches its status")

	want := map[string]any{"job-001": expectedCurrentWorkflowStatus(), "job-002": expectedCurrentWorkflowStatus()}
	for _, row := range res.Rows {
		assertMilestoneStatus(t, row, fields, want)
	}
}

// With several status changes for a job in one batch, the latest one wins,
// whatever order the events arrive in.
func TestStatusesFromEventsLatestWins(t *testing.T) {
	t.Parallel()

	statuses := statusesFromEvents(map[string][]common.SubscriptionEvent{
		"job-001": {
			statusChangedEvent(t, "job-001", "2026-11-10T15:00:02Z", "Newest"),
			statusChangedEvent(t, "job-001", "2026-11-10T15:00:01Z", "Older"),
		},
		"job-002": {SubscriptionEvent{"topicName": "job_updated"}},
	})

	assert.Equal(t, len(statuses), 1)
	assert.Equal(t, statuses["job-001"]["name"], "Newest")
}
