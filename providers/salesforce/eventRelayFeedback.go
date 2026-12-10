package salesforce

import (
	"context"
	"errors"
	"fmt"

	"github.com/amp-labs/connectors/common"
)

var errMissingEventRelayID = errors.New("event relay ID is required")

// eventRelayFeedbackFields are the EventRelayFeedback fields EventRelayFeedback reads.
const eventRelayFeedbackFields = "Id,EventRelayConfigId,EventRelayNumber,Status,ErrorCode,ErrorIdentifier," +
	"ErrorMessage,ErrorTime,LastRelayedEventTime,RemoteResource"

// EventRelayFeedback is Salesforce's record of how an event relay runs: its status and the last error
// it met while relaying events to Amazon EventBridge, such as AWS refusing the partner event source.
// Salesforce keeps one per EventRelayConfig. Empty fields were null. Times are as Salesforce writes
// them, in UTC, e.g. "2026-12-01T01:25:31.000+0000".
//
// nolint: lll
// https://developer.salesforce.com/docs/atlas.en-us.object_reference.meta/api/sforce_api_objects_eventrelayfeedback.htm
//
//nolint:tagliatelle
type EventRelayFeedback struct {
	Id string `json:"Id"`
	// EventRelayConfigId is the ID of the EventRelayConfig the feedback is about.
	EventRelayConfigId string `json:"EventRelayConfigId"`
	EventRelayNumber   string `json:"EventRelayNumber"`
	// Status is RUNNING, ERROR, PAUSED or STOPPED. In ERROR no events are relayed, and
	// Salesforce tries periodically to recover on its own.
	Status string `json:"Status"`
	// ErrorCode is the code of the last error, e.g.
	// sfdc.platform.eventbus.relay.aws.partner.eventsource.connect.error.
	ErrorCode string `json:"ErrorCode"`
	// ErrorIdentifier identifies an unexpected system error.
	ErrorIdentifier string `json:"ErrorIdentifier"`
	// ErrorMessage is the message of the last error.
	ErrorMessage string `json:"ErrorMessage"`
	// ErrorTime is when the last error happened.
	ErrorTime string `json:"ErrorTime"`
	// LastRelayedEventTime is when the last event was relayed.
	LastRelayedEventTime string `json:"LastRelayedEventTime"`
	// RemoteResource is the partner event source, aws.partner/salesforce.com/<orgID>/<channelID>.
	RemoteResource string `json:"RemoteResource"`
}

type eventRelayFeedbackQuery struct {
	Records []EventRelayFeedback `json:"records"`
}

// EventRelayFeedback reads Salesforce's feedback on the event relay with the given ID, the
// EventRelayConfig's ID (the registration's RegistrationRef). It makes one SOQL query and changes
// nothing. It returns nil and no error when Salesforce has no feedback for the relay yet.
// EventRelayFeedback is available from API version 56.0.
//
// nolint: lll
// https://developer.salesforce.com/docs/atlas.en-us.object_reference.meta/api/sforce_api_objects_eventrelayfeedback.htm
func (c *Connector) EventRelayFeedback(ctx context.Context, relayID string) (*EventRelayFeedback, error) {
	if relayID == "" {
		return nil, errMissingEventRelayID
	}

	location, err := c.getRestApiURL("query")
	if err != nil {
		return nil, err
	}

	soql := fmt.Sprintf("SELECT %s FROM EventRelayFeedback WHERE EventRelayConfigId = '%s' LIMIT 1",
		eventRelayFeedbackFields, escapeSOQLString(relayID))
	location.WithQueryParam("q", soql)

	resp, err := c.Client.Get(ctx, location.String())
	if err != nil {
		return nil, fmt.Errorf("error reading event relay feedback: %w", err)
	}

	res, err := common.UnmarshalJSON[eventRelayFeedbackQuery](resp)
	if err != nil {
		return nil, fmt.Errorf("error reading event relay feedback: %w", err)
	}

	if res == nil || len(res.Records) == 0 {
		return nil, nil //nolint:nilnil
	}

	return &res.Records[0], nil
}
