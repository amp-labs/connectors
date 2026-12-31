package acculynx

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/parallelfetch"
)

// AccuLynx has no batch read endpoint; GetRecordsByIds fans out per id
// (capped by maxConcurrentChildFetch) and preserves input order.
//
// Associations are served from the single-record payload itself: AccuLynx
// expands them inline via ?includes= rather than exposing a separate endpoint,
// so no extra request is needed to satisfy the associations argument.

var errBatchReadEmptyResponse = errors.New("acculynx: empty response body for record fetch")

// batchReadableObjects lists objects the connector can hydrate by id via a
// single-record GET. Users were added for the appointment->user association:
// an appointment's calendar id equals its user id, so the server hydrates the
// user directly. Not every calendar is a user (company/crew calendars 404), so
// GetRecordsByIds reports ids that are not found as not-found failures instead
// of failing the call.
// jobs/representatives hydrates the per-job company-representative singleton:
// the record id is the job id (matching write/delete for representatives), and
// the fetch routes to /jobs/{jobId}/representatives/company — see
// singleRecordURL. AccuLynx rotates the representative's own id on every
// assignment, so the job id is the only stable identity for the slot.
//
//nolint:gochecknoglobals
var batchReadableObjects = datautils.NewStringSet(
	objectContacts, objectJobs, objectUsers, objectJobsRepresentatives)

//nolint:revive
func (c *Connector) GetRecordsByIds(
	ctx context.Context,
	objectName string,
	recordIds []string,
	fields []string,
	associations []string,
) (*common.BatchReadResult, error) {
	return c.GetRecordsByIdsFromEvents(ctx, objectName, recordIds, fields, associations, nil)
}

// GetRecordsByIdsFromEvents is GetRecordsByIds, except that a job whose events
// include job.milestone.status.current_changed takes its current status from
// that event instead of calling GET /jobs/{jobId}/milestones/current.
//
//nolint:revive
func (c *Connector) GetRecordsByIdsFromEvents(
	ctx context.Context,
	objectName string,
	recordIds []string,
	fields []string,
	associations []string,
	events map[string][]common.SubscriptionEvent,
) (*common.BatchReadResult, error) {
	objectName = strings.ToLower(objectName)

	if !batchReadableObjects.Has(objectName) {
		return nil, fmt.Errorf("%w: %s (only contacts, jobs, users and jobs/representatives supported)",
			common.ErrGetRecordNotSupportedForObject, objectName)
	}

	if len(recordIds) == 0 {
		return common.NewBatchReadResult([]common.ReadResultRow{}), nil
	}

	fieldSet := datautils.NewSetFromList(fields)
	eventStatuses := statusesFromEvents(events)

	// Keyed by position so rows keep requested order.
	tasks := make([]parallelfetch.Task[int, common.ReadResultRow], len(recordIds))

	for i, recordID := range recordIds {
		idx, currentID := i, recordID

		tasks[idx] = func(ctx context.Context) (int, *common.ReadResultRow, error) {
			row, err := c.fetchSingleRecord(ctx, objectName, currentID, fieldSet, associations,
				eventStatuses[currentID])
			if err != nil {
				return idx, nil, fmt.Errorf("fetch %s/%s: %w", objectName, currentID, err)
			}

			return idx, &row, nil
		}
	}

	// Fetches every id, even when some fail.
	result := parallelfetch.Execute(ctx, tasks, maxConcurrentChildFetch)

	out := compactFound(result.Records, len(recordIds))

	// The embedded payload requested above still has to be lifted into
	// Associations; without this the caller receives a full record and an empty
	// associations map. Mirrors what the read path does via parseReadResponse.
	if objectName == objectJobs && slices.Contains(associations, jobContactsAssociation) {
		extractJobContacts(out)
	}

	batch := common.NewBatchReadResult(out)

	// Every per-id error is a failure; the error joins the ones that are not not-found.
	return batch, batch.ReportFetchErrors(recordIds, result.Errors)
}

// isNotFound reports whether err represents a 404 from AccuLynx. The base JSON
// HTTP client maps a 404 to a retryable *common.HTTPError rather than
// common.ErrNotFound, so the HTTP status is inspected directly — mirroring the
// google calendar connector's handling.
func isNotFound(err error) bool {
	if errors.Is(err, common.ErrNotFound) {
		return true
	}

	if httpErr, ok := errors.AsType[*common.HTTPError](err); ok {
		return httpErr.Status == http.StatusNotFound
	}

	return false
}

// compactFound returns the found records in requested order.
func compactFound(records map[int]common.ReadResultRow, total int) []common.ReadResultRow {
	out := make([]common.ReadResultRow, 0, total)

	for i := range total {
		if row, ok := records[i]; ok {
			out = append(out, row)
		}
	}

	return out
}

// singleRecordURL builds the get-by-id URL for a batch-readable object. Most
// objects follow /{object}/{id}; jobs/representatives is the exception — its
// id is the job id and the record lives at the role-singleton path.
func (c *Connector) singleRecordURL(objectName, recordID string) (*urlbuilder.URL, error) {
	if objectName == objectJobsRepresentatives {
		return urlbuilder.New(c.ProviderInfo().BaseURL, c.modulePath(),
			"jobs", recordID, "representatives", "company")
	}

	return urlbuilder.New(c.ProviderInfo().BaseURL, c.modulePath(), objectName, recordID)
}

func (c *Connector) fetchSingleRecord(
	ctx context.Context,
	objectName, recordID string,
	fieldSet datautils.StringSet,
	associations []string,
	eventStatus map[string]any,
) (common.ReadResultRow, error) {
	url, err := c.singleRecordURL(objectName, recordID)
	if err != nil {
		return common.ReadResultRow{}, err
	}

	// Single-record endpoints accept the same ?includes= expansions as their
	// list counterparts, so the enriched record carries the object's default
	// expansions plus any requested association — keeping an enriched webhook
	// payload identical in shape to the same record read from a list.
	applyIncludes(url, objectName, common.ReadParams{AssociatedObjects: associations})

	resp, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return common.ReadResultRow{}, err
	}

	raw, err := common.UnmarshalJSON[map[string]any](resp)
	if err != nil {
		return common.ReadResultRow{}, err
	}

	if raw == nil {
		return common.ReadResultRow{}, errBatchReadEmptyResponse
	}

	rawCopy := *raw

	fields, err := c.withCustomFields(ctx, objectName, recordID, fieldSet, rawCopy)
	if err != nil {
		return common.ReadResultRow{}, err
	}

	if objectName == objectJobs && wantsMilestoneStatus(fieldSet.List()) {
		if err := c.addMilestoneStatus(ctx, recordID, eventStatus, rawCopy, fields); err != nil {
			return common.ReadResultRow{}, err
		}
	}

	return common.ReadResultRow{
		Id:     recordID,
		Fields: pickFields(fields, fieldSet),
		Raw:    rawCopy,
	}, nil
}

// withCustomFields returns the record's fields: raw itself, or a clone with the
// custom field values added when the caller asked for a field raw lacks.
// Custom fields live behind their own endpoint, as on the read path. Without
// them, an update event fired by job.custom-field.value_changed would carry the
// record minus the very field that changed.
func (c *Connector) withCustomFields(
	ctx context.Context,
	objectName, recordID string,
	fieldSet datautils.StringSet,
	raw map[string]any,
) (map[string]any, error) {
	if !usesCustomFields(objectName) || !requestsMissingField(raw, fieldSet) {
		return raw, nil
	}

	values, err := c.fetchCustomFieldValuesForRecord(ctx, objectName, recordID)
	if err != nil {
		return nil, fmt.Errorf("fetch custom field values: %w", err)
	}

	// Raw stays as AccuLynx returned it, matching the read path.
	fields := maps.Clone(raw)
	for _, value := range values {
		fields[slugFromLabel(value.Label)] = unwrapValueItems(value.Values)
	}

	return fields, nil
}

// requestsMissingField reports whether the caller wants a field the record
// payload doesn't carry. Custom fields are never on it, so only then is the
// extra custom-fields call worth making. An empty fieldSet means every field.
func requestsMissingField(raw map[string]any, fieldSet datautils.StringSet) bool {
	if len(fieldSet) == 0 {
		return true
	}

	keys := make(datautils.StringSet, len(raw))
	for k := range raw {
		keys.AddOne(strings.ToLower(k))
	}

	for field := range fieldSet {
		// The milestone status fields are added separately (workflowstatus.go),
		// so they are never on the payload but don't need custom fields either.
		if !keys.Has(strings.ToLower(field)) && !hasField(milestoneStatusFields, field) {
			return true
		}
	}

	return false
}

// pickFields filters raw to entries in fieldSet. Empty fieldSet returns a
// shallow clone of raw. Matches case-insensitively because AccuLynx uses
// camelCase keys but the framework lower-cases requested field names.
func pickFields(raw map[string]any, fieldSet datautils.StringSet) map[string]any {
	if len(fieldSet) == 0 {
		out := make(map[string]any, len(raw))
		maps.Copy(out, raw)

		return out
	}

	out := make(map[string]any, len(fieldSet))

	for k, v := range raw {
		if fieldSet.Has(k) {
			out[k] = v

			continue
		}

		lower := strings.ToLower(k)
		if fieldSet.Has(lower) {
			out[lower] = v
		}
	}

	return out
}
