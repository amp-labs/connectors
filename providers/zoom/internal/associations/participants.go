package associations

import (
	"context"
	"errors"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/parallelfetch"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

type participantsResponse struct {
	recordItems

	NextPage string
}

// Creates and executes a batch of requests to fetch participants.
// The participantsResponse will have list of participants and next page token.
func fetchParticipants(ctx context.Context,
	base *core.Base,
	meetingInstanceIds []readhelper.RowID,
	pageTokens map[string]string,
	recordCounter int,
) (datautils.Map[string, participantsResponse], error) {
	tasks := make([]parallelfetch.BatchTask[string, participantsResponse], len(meetingInstanceIds))

	for index, meetingInstanceId := range meetingInstanceIds {
		url, err := base.GetMeetingParticipantUrl(meetingInstanceId)
		if err != nil {
			return nil, err
		}

		url.WithQueryParam("page_size", core.DefaultPageSize)

		if token, ok := pageTokens[meetingInstanceId]; ok {
			url.WithQueryParam("next_page_token", token)
		}

		tasks[index] = parallelfetch.BatchTask[string, participantsResponse]{
			ID: meetingInstanceId,
			Request: common.BatchRequest{
				Method: http.MethodGet,
				URL:    url.String(),
			},
			Decode: parseParticipantsResponse(recordCounter),
		}
	}

	result, err := parallelfetch.ExecuteBatch(ctx, base.JSONHTTPClient(), tasks)
	if err != nil {
		return nil, err
	}

	for meetingId, err := range result.Errors {
		if isNotFound(err) {
			// No participants and also means no next page.
			result.Records[meetingId] = participantsResponse{
				recordItems: make(recordItems),
				NextPage:    "",
			}
			delete(result.Errors, meetingId)
		}
	}

	if len(result.Errors) != 0 {
		return nil, errors.Join(result.Errors.Values()...)
	}

	return result.Records, nil
}
