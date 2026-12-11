package associations

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/parallelfetch"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

type (
	recordItem        map[string]any
	recordId          = string
	recordItems       map[recordId]recordItem
	meetingUrlBuilder func(meetingInstanceId string) (*urlbuilder.URL, error)
)

// meetingInstanceAssociationsToObject fetches an association for multiple Meetings
// concurrently and groups the resulting records by their parent Meeting ID.
//
// Each returned association contains the associated record's identifier and
// raw response data. If fetching any association fails, the collected errors
// are returned together.
func meetingInstanceAssociationsToObject(ctx context.Context,
	base *core.Base,
	meetingInstanceIds []readhelper.RowID,
	urlBuilder meetingUrlBuilder,
	decoder parallelfetch.BatchDecoder[recordItems],
) (map[readhelper.RowID][]common.Association, error) {
	tasks := make([]parallelfetch.BatchTask[string, recordItems], len(meetingInstanceIds))
	for index, meetingInstanceId := range meetingInstanceIds {
		url, err := urlBuilder(meetingInstanceId)
		if err != nil {
			return nil, err
		}

		tasks[index] = parallelfetch.BatchTask[string, recordItems]{
			ID: meetingInstanceId,
			Request: common.BatchRequest{
				Method: http.MethodGet,
				URL:    url.String(),
			},
			Decode: decoder,
		}
	}

	result, err := parallelfetch.ExecuteBatch(ctx, base.JSONHTTPClient(), tasks)
	if err != nil {
		return nil, err
	}

	for meetingId, err := range result.Errors {
		if isNotFound(err) {
			result.Records[meetingId] = make(recordItems)
			delete(result.Errors, meetingId)
		}
	}

	if len(result.Errors) != 0 {
		return nil, errors.Join(result.Errors.Values()...)
	}

	return buildAssociations(result.Records), nil
}

func meetingInstanceAssociationsToParticipants(ctx context.Context,
	base *core.Base,
	meetingInstanceIds []readhelper.RowID,
) (map[readhelper.RowID][]common.Association, error) {
	meetingRecords := make(map[readhelper.RowID]recordItems)
	nextMeetingIds := meetingInstanceIds

	pageTokens := make(map[string]string)
	for len(nextMeetingIds) != 0 {
		participants, err := fetchParticipants(ctx, base, nextMeetingIds, pageTokens)
		if err != nil {
			return nil, err
		}

		nextMeetingIds = make([]string, 0)
		pageTokens = make(map[string]string)

		for meetingId, data := range participants {
			meetingRecords[meetingId] = datautils.MergeMaps(
				meetingRecords[meetingId], // previous participant records
				data.recordItems,          // current participant records
			)

			if data.NextPage != "" {
				nextMeetingIds = append(nextMeetingIds, meetingId)
				pageTokens[meetingId] = data.NextPage
			}
		}
	}

	return buildAssociations(meetingRecords), nil
}

func buildAssociations(meetingRecords map[string]recordItems) map[readhelper.RowID][]common.Association {
	registry := make(map[readhelper.RowID][]common.Association)
	for meetingId, records := range meetingRecords {
		registry[meetingId] = make([]common.Association, len(records))

		idx := 0

		for objectId, record := range records {
			if strings.HasPrefix(objectId, anonymousUserPrefix) {
				objectId = ""
			}

			registry[meetingId][idx] = common.Association{
				ObjectId:                    objectId,
				Raw:                         record,
				ProviderAssociationMetadata: nil,
			}
			idx += 1
		}
	}

	return registry
}
