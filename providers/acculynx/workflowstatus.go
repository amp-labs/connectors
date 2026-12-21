package acculynx

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/amp-labs/amp-common/simultaneously"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/logging"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
)

// AccuLynx job workflow status:
//
// A workflow status is a step inside a milestone (e.g. "Follow Up" under
// Prospect). The /jobs list and GET /jobs/{jobId} carry only
// the milestone (currentMilestone, milestoneDate); /jobs ?includes= supports
// contact and initialAppointment only, so the status cannot be expanded
// inline. It lives exclusively on GET /jobs/{jobId}/milestones/current
// ?includes=status, whose "statuses" array holds one entry with
// isCurrent: true:
//
//	{
//	  "id": "...", "_link": "...", "name": "consultation", "isCurrent": true,
//	  "duration": {"startDate": "...", "endDate": "..."},
//	  "workflowStatus": {"id": "...", "name": "consultation"}
//	}
//
// workflowStatus.id is the stable status key. The entry is
// exposed on jobs as the virtual field AMPERSAND-currentMilestoneStatus, as
// AccuLynx sends it except for duration.endDate (see currentStatus), and its
// name alone as AMPERSAND-currentMilestoneStatusName.
//
// The fetch costs one extra call per job, so it runs only when the caller
// selects either field — reads that select neither are unchanged.
// Accounts without custom workflows answer with an empty "statuses" array
// (verified live; the spec also documents a 412 for that case).
//
// References:
//   - https://apidocs.acculynx.com/reference/getcurrentjobmilestone

// Virtual fields: not native to AccuLynx, hence the AMPERSAND- prefix.
const (
	fieldMilestoneStatus     = "AMPERSAND-currentMilestoneStatus"
	fieldMilestoneStatusName = "AMPERSAND-currentMilestoneStatusName"
)

//nolint:gochecknoglobals
var milestoneStatusFields = []string{fieldMilestoneStatus, fieldMilestoneStatusName}

// currentMilestoneResponse is the part of GET /jobs/{jobId}/milestones/current
// the status lookup needs.
type currentMilestoneResponse struct {
	Id        string           `json:"id"`
	JobId     string           `json:"jobId"`
	Statuses  []map[string]any `json:"statuses"`
	Name      string           `json:"name"`
	IsCurrent bool             `json:"isCurrent"`
	Link      string           `json:"_link"`
	Duration  struct {
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
	} `json:"duration"`
}

// wantsMilestoneStatus reports whether the caller selected either milestone
// status field.
func wantsMilestoneStatus(fields []string) bool {
	return slices.ContainsFunc(milestoneStatusFields, func(name string) bool {
		return hasField(fields, name)
	})
}

// hasField matches case-insensitively: the framework may lowercase requested
// field names.
func hasField(fields []string, name string) bool {
	return slices.ContainsFunc(fields, func(field string) bool {
		return strings.EqualFold(field, name)
	})
}

// milestoneStatusValues returns both virtual fields for a current status, or
// null for both when the job has none.
func milestoneStatusValues(status map[string]any) map[string]any {
	if status == nil {
		return map[string]any{fieldMilestoneStatus: nil, fieldMilestoneStatusName: nil}
	}

	return map[string]any{fieldMilestoneStatus: status, fieldMilestoneStatusName: status["name"]}
}

// attachWorkflowStatusRows returns a row post-processor that fetches each job's
// current workflow status concurrently. Both virtual fields go on Raw; Fields
// gets the selected ones. A job with no current status gets null; a job whose
// fetch failed keeps the fields absent (see workflowStatusFor).
func (c *Connector) attachWorkflowStatusRows(ctx context.Context, fields []string) readhelper.RowPostProcessor {
	return func(rows []common.ReadResultRow) error {
		statuses := make([]map[string]any, len(rows))
		fetched := make([]bool, len(rows))
		jobs := make([]simultaneously.Job, 0, len(rows))

		for idx := range rows {
			jobID, _ := rows[idx].Raw["id"].(string)
			if jobID == "" {
				continue
			}

			jobs = append(jobs, func(ctx context.Context) error {
				status, ok, err := c.workflowStatusFor(ctx, jobID)
				statuses[idx], fetched[idx] = status, ok

				return err
			})
		}

		if err := simultaneously.DoCtx(ctx, maxConcurrentChildFetch, jobs...); err != nil {
			return err
		}

		for idx := range rows {
			if !fetched[idx] {
				continue
			}

			for name, value := range milestoneStatusValues(statuses[idx]) {
				rows[idx].Raw[name] = value

				if hasField(fields, name) {
					rows[idx].Fields[strings.ToLower(name)] = value
				}
			}
		}

		return nil
	}
}

// addMilestoneStatus is the GetRecordsByIds counterpart of
// attachWorkflowStatusRows, so a job fetched for a webhook carries its current
// status. A non-nil eventStatus (from statusesFromEvents) is used as is and
// saves the fetch. It writes to both maps because fields may be a clone of raw
// with custom fields added.
func (c *Connector) addMilestoneStatus(
	ctx context.Context, jobID string, eventStatus map[string]any, raw, fields map[string]any,
) error {
	status := eventStatus
	if status == nil {
		fetched, ok, err := c.workflowStatusFor(ctx, jobID)
		if err != nil || !ok {
			return err
		}

		status = fetched
	}

	values := milestoneStatusValues(status)
	maps.Copy(raw, values)
	maps.Copy(fields, values)

	return nil
}

// workflowStatusFor fetches one job's current workflow status. A failed fetch
// (404 for a job deleted since it was listed, 412, 429, 5xx) returns ok=false
// rather than an error, so the job record is still returned — without the
// field, so a status stored downstream is kept rather than cleared. Skips are
// logged because they are otherwise indistinguishable from a job that was
// never enriched. Only the caller's own cancellation is returned as an error.
func (c *Connector) workflowStatusFor(ctx context.Context, jobID string) (map[string]any, bool, error) {
	statuses, err := c.fetchMilestoneStatuses(ctx, jobID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, fmt.Errorf("fetch workflow status for job %s: %w", jobID, ctx.Err())
		}

		logging.Logger(ctx).Warn("could not fetch job workflow status, leaving it unset",
			"jobId", jobID, "error", err.Error())

		return nil, false, nil
	}

	return currentStatus(statuses), true, nil
}

// currentStatus returns the isCurrent entry without its duration.endDate, or
// nil when the job has none (empty or missing "statuses", or no entry flagged
// current).
func currentStatus(statuses []map[string]any) map[string]any {
	for _, status := range statuses {
		if current, _ := status["isCurrent"].(bool); !current {
			continue
		}

		// The current status has not ended, so AccuLynx fills endDate with the
		// server clock (seen live on the current milestone's own duration).
		// Kept, it would change on every read and make every job look modified
		// downstream; the time in status is still derivable from startDate.
		if duration, ok := status["duration"].(map[string]any); ok {
			delete(duration, "endDate")
		}

		return status
	}

	return nil
}

// fetchMilestoneStatuses returns the "statuses" array of the job's current
// milestone.
func (c *Connector) fetchMilestoneStatuses(ctx context.Context, jobID string) ([]map[string]any, error) {
	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, c.modulePath(),
		objectJobs, jobID, "milestones", "current")
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("includes", "status")

	resp, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	milestone, err := common.UnmarshalJSON[currentMilestoneResponse](resp)
	if err != nil {
		return nil, err
	}

	if milestone == nil {
		return nil, nil
	}

	return milestone.Statuses, nil
}

const topicMilestoneStatusChanged = "job.milestone.status.current_changed"

// statusesFromEvents returns, per job id, the current status carried by its
// latest job.milestone.status.current_changed event. Jobs without one are
// absent, so their status is fetched.
func statusesFromEvents(events map[string][]common.SubscriptionEvent) map[string]map[string]any {
	out := make(map[string]map[string]any)

	for jobID, jobEvents := range events {
		latest := int64(-1)

		for _, event := range jobEvents {
			accuEvent, ok := event.(SubscriptionEvent)
			if !ok {
				continue
			}

			status, ok := accuEvent.milestoneStatus()
			if !ok {
				continue
			}

			if ts, _ := accuEvent.EventTimeStampNano(); ts >= latest {
				latest, out[jobID] = ts, status
			}
		}
	}

	return out
}

// milestoneStatus converts a job.milestone.status.current_changed payload's
// event.job.milestone.status into the entry GET /milestones/current returns
// (see currentStatus), so both paths deliver the same value:
//
//	{"id", "_link", "name", "date", "changedBy", "workflowStatus"}
//	-> {"id", "_link", "name", "isCurrent": true, "duration": {"startDate": date}, "workflowStatus"}
func (e SubscriptionEvent) milestoneStatus() (map[string]any, bool) {
	if topic, _ := e.RawEventName(); topic != topicMilestoneStatusChanged {
		return nil, false
	}

	job, err := e.objectWrapper()
	if err != nil {
		return nil, false
	}

	milestone, _ := job["milestone"].(map[string]any)
	status, _ := milestone["status"].(map[string]any)

	if id, _ := status["id"].(string); id == "" {
		return nil, false
	}

	link, _ := status["_link"].(string)

	return map[string]any{
		"id": status["id"],
		// The webhook links to .../status/{id}, the API to .../statuses/{id}.
		"_link":          strings.Replace(link, "/status/", "/statuses/", 1),
		"name":           status["name"],
		"isCurrent":      true,
		"duration":       map[string]any{"startDate": status["date"]},
		"workflowStatus": status["workflowStatus"],
	}, true
}
