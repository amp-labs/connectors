package core

import (
	"net/url"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/interpreter"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/httpkit"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/zoom/internal/metadata"
)

const (
	DefaultPageSize = "300"

	apiVersion = "v2"
)

type Base struct {
	// Basic connector
	*components.Connector

	// Require authenticated client
	common.RequireAuthenticatedClient
}

func NewBase(params common.ConnectorParams) (*Base, error) {
	return components.Init(providers.Zoom, params, constructor)
}

func constructor(params common.ConnectorParams, base *components.Connector) (*Base, error) {
	errorHandler := interpreter.ErrorHandler{
		JSON: interpreter.NewFaultyResponder(errorFormats, nil),
	}.Handle
	base.SetErrorHandler(errorHandler)

	return &Base{
		Connector: base,
	}, nil
}

func (b Base) GetReadURL(objectName string) (*urlbuilder.URL, error) {
	path, err := metadata.Catalog.ReadPath(objectName)
	if err != nil {
		return nil, err
	}

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, path)
}

func (b Base) GetReadUrlForUser(objectName, userId string) (*urlbuilder.URL, error) {
	path, err := metadata.Catalog.ReadPathWithIds(objectName,
		httpkit.PathIdentifier{
			Name:  "userId",
			Value: userId,
		},
	)
	if err != nil {
		return nil, err
	}

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, path)
}

func (b Base) GetWriteURL(objectName string) (*urlbuilder.URL, error) {
	path := objectNameToWritePath.Get(objectName)

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, path)
}

// GetMeetingParticipantUrl returns the URL for listing meeting participants.
// Either meeting id or meeting instance id could be used but connector uses only the instance id,
// which must be encoded.
//
// See https://developers.zoom.us/docs/api/meetings/#tag/meetings/get/past_meetings/%7BmeetingId%7D/participants
func (b Base) GetMeetingParticipantUrl(meetingInstanceId string) (*urlbuilder.URL, error) {
	encodedId := url.QueryEscape(meetingInstanceId)

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, "past_meetings", encodedId, "participants")
}

// GetMeetingTranscriptUrl returns the API URL for retrieving a meeting instance's transcript.
// meetingInstanceId must identify the meeting instance, not the scheduled meeting.
//
// See https://developers.zoom.us/docs/api/meetings/#tag/meeting-transcript/get/meetings/%7BmeetingId%7D/transcript
func (b Base) GetMeetingTranscriptUrl(meetingInstanceId string) (*urlbuilder.URL, error) {
	encodedId := url.QueryEscape(meetingInstanceId)

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, "meetings", encodedId, "transcript")
}

// GetMeetingSummaryUrl returns the API URL for retrieving a meeting instance's summary.
// meetingInstanceId must identify the meeting instance, not the scheduled meeting.
// https://developers.zoom.us/docs/api/meetings/#tag/summaries/get/meetings/%7BmeetingId%7D/meeting_summary
func (b Base) GetMeetingSummaryUrl(meetingInstanceId string) (*urlbuilder.URL, error) {
	encodedId := url.QueryEscape(meetingInstanceId)

	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, "meetings", encodedId, "meeting_summary")
}

// GetUserSelfUrl returns the API url for getting a user description of self.
// https://developers.zoom.us/docs/api/users/#tag/users/get/users/%7BuserId%7D
func (b Base) GetUserSelfUrl() (*urlbuilder.URL, error) {
	return urlbuilder.New(b.ProviderInfo().BaseURL, apiVersion, "users", "me")
}

var objectNameToWritePath = datautils.NewDefaultMap(map[string]string{ // nolint: gochecknoglobals
	ObjectNameContactGroup:  "/contacts/groups",
	ObjectNameUser:          "/users",
	ObjectNameGroup:         "/groups",
	ObjectNameTrackingField: "/tracking_fields",
	ObjectNameDevice:        "/devices",
	ObjectNameH322Device:    "/h323/devices",
	// User scoped objects can only be created with respect to self by using /me URI part.
	ObjectNameMeetings.Self: "/users/me/meetings",
	ObjectNameTsp.Self:      "/users/me/tsp",
	ObjectNameWebinars.Self: "/users/me/webinars",
}, func(objectName string) (path string) {
	return objectName
})
