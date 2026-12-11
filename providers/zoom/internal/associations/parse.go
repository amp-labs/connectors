package associations

import (
	"errors"
	"fmt"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
	"github.com/google/uuid"
)

// Zoom's documented 404 error codes for the association endpoints.
const (
	// Code is applicable for participants, summary, instances.
	// https://developers.zoom.us/docs/api/meetings/#tag/meetings/get/past_meetings/%7BmeetingId%7D/participants
	// https://developers.zoom.us/docs/api/meetings/#tag/summaries/get/meetings/%7BmeetingId%7D/meeting_summary
	// https://developers.zoom.us/docs/api/meetings/#tag/meetings/get/past_meetings/%7BmeetingId%7D/instances
	errCodeMeetingNotFound = 3001
	// Code is applicable for transcript.
	// https://developers.zoom.us/docs/api/meetings/#tag/meeting-transcript/get/meetings/%7BmeetingId%7D/transcript
	errCodeTranscriptNotFound = 3322

	// Prefix used for synthetic IDs to prevent participants with an empty user_id
	// from overwriting each other in the map.
	anonymousUserPrefix = "external_user_"
)

// parseMeetingItem treats the entire JSON response as one record.
func parseMeetingItem(response *common.JSONHTTPResponse, identifierField string) (recordItems, error) {
	body, ok := response.Body()
	if !ok {
		return make(recordItems), nil
	}

	record, err := jsonquery.Convertor.ObjectToMap(body)
	if err != nil {
		return nil, err
	}

	if len(record) == 0 {
		return make(recordItems), nil
	}

	identifier, err := jsonquery.New(body).StringRequired(identifierField)
	if err != nil {
		return nil, err
	}

	return recordItems{identifier: record}, nil
}

func parseParticipantsResponse(response *common.JSONHTTPResponse) (participantsResponse, error) {
	result := participantsResponse{
		recordItems: make(recordItems),
		NextPage:    "",
	}

	body, ok := response.Body()
	if !ok {
		return result, nil
	}

	array, err := jsonquery.New(body).ArrayOptional("participants")
	if err != nil {
		return result, err
	}

	for _, item := range array {
		record, err := jsonquery.Convertor.ObjectToMap(item)
		if err != nil {
			return result, err
		}

		identifier, err := jsonquery.New(item).TextWithDefault("user_id", "")
		if err != nil {
			return result, err
		}

		// Use a synthetic ID when user_id is empty.
		// Zoom external participants often have many empty fields, but user_id
		// is generally available.
		// The fallback prevents records with empty IDs from overwriting each other in the map.
		if identifier == "" {
			identifier = fmt.Sprintf("%s%s", anonymousUserPrefix, uuid.New())
		}

		result.recordItems[identifier] = record
	}

	nextPageToken, err := jsonquery.New(body).StringRequired("next_page_token")
	result.NextPage = nextPageToken

	return result, err
}

func isNotFound(err error) bool {
	respErr, ok := errors.AsType[core.ResponseError](err)

	return ok && (respErr.Code == errCodeMeetingNotFound || respErr.Code == errCodeTranscriptNotFound)
}
