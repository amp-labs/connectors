package salesforce

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"gotest.tools/v3/assert"
)

const testEventRelayID = "7k2gL0000046h6PQAQ"

// testEventRelayFeedbackSOQL is the one query EventRelayFeedback makes for testEventRelayID.
const testEventRelayFeedbackSOQL = "SELECT Id,EventRelayConfigId,EventRelayNumber,Status,ErrorCode," +
	"ErrorIdentifier,ErrorMessage,ErrorTime,LastRelayedEventTime,RemoteResource " +
	"FROM EventRelayFeedback WHERE EventRelayConfigId = '7k2gL0000046h6PQAQ' LIMIT 1"

// eventRelayFeedbackInError is a query answer for a relay whose partner event source AWS refused.
// It is built from the object reference's fields and error codes and from the error Salesforce
// showed on a relay on 2026-11-30, when EventBridge refused every new Salesforce event source;
// the org, channel and request IDs are made up.
const eventRelayFeedbackInError = `{
  "totalSize": 1,
  "done": true,
  "records": [
    {
      "attributes": {
        "type": "EventRelayFeedback",
        "url": "/services/data/v60.0/sobjects/EventRelayFeedback/0Yh8a000000CaFzCAK"
      },
      "Id": "0Yh8a000000CaFzCAK",
      "EventRelayConfigId": "7k2gL0000046h6PQAQ",
      "EventRelayNumber": "ER-000042",
      "Status": "ERROR",
      "ErrorCode": "sfdc.platform.eventbus.relay.aws.partner.eventsource.connect.error",
      "ErrorIdentifier": null,
      "ErrorMessage": "The configured event relay encountered an error while connecting to Amazon EventBridge. ` +
	`LimitExceededException: The requested resource exceeds the maximum number allowed. ` +
	`(Service: EventBridge, Status Code: 400, Request ID: 3d5b9f62-7c1e-4f0a-9b8d-2e6a4c1f8b07)",
      "ErrorTime": "2026-12-01T01:25:31.000+0000",
      "LastRelayedEventTime": null,
      "RemoteResource": "aws.partner/salesforce.com/00DRM000000Fxts2AC/0YLRM0000004Dfg4AE"
    }
  ]
}`

func TestEventRelayFeedback(t *testing.T) { //nolint:funlen
	t.Parallel()

	feedbackQuery := mockcond.And{
		mockcond.MethodGET(),
		mockcond.Path("/services/data/v60.0/query"),
		mockcond.QueryParam("q", testEventRelayFeedbackSOQL),
	}

	tests := []struct {
		name     string
		relayID  string
		server   *httptest.Server
		expected *EventRelayFeedback
		wantErr  bool
	}{
		{
			name:    "relay in error returns Salesforce's error",
			relayID: testEventRelayID,
			server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    feedbackQuery,
				Then:  mockserver.ResponseString(http.StatusOK, eventRelayFeedbackInError),
			}.Server(),
			expected: &EventRelayFeedback{
				Id:                 "0Yh8a000000CaFzCAK",
				EventRelayConfigId: testEventRelayID,
				EventRelayNumber:   "ER-000042",
				Status:             "ERROR",
				ErrorCode:          "sfdc.platform.eventbus.relay.aws.partner.eventsource.connect.error",
				ErrorMessage: "The configured event relay encountered an error while connecting to " +
					"Amazon EventBridge. LimitExceededException: The requested resource exceeds the maximum " +
					"number allowed. (Service: EventBridge, Status Code: 400, " +
					"Request ID: 3d5b9f62-7c1e-4f0a-9b8d-2e6a4c1f8b07)",
				ErrorTime:      "2026-12-01T01:25:31.000+0000",
				RemoteResource: "aws.partner/salesforce.com/00DRM000000Fxts2AC/0YLRM0000004Dfg4AE",
			},
		},
		{
			name:    "no feedback yet is nil without an error",
			relayID: testEventRelayID,
			server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    feedbackQuery,
				Then:  mockserver.ResponseString(http.StatusOK, `{"totalSize": 0, "done": true, "records": []}`),
			}.Server(),
			expected: nil,
		},
		{
			name:    "a refused query is an error",
			relayID: testEventRelayID,
			server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    feedbackQuery,
				Then: mockserver.ResponseString(http.StatusBadRequest, `[{
					"message": "sObject type 'EventRelayFeedback' is not supported.",
					"errorCode": "INVALID_TYPE"
				}]`),
			}.Server(),
			wantErr: true,
		},
		{
			name:    "a missing relay ID is an error without a call",
			relayID: "",
			server:  mockserver.Dummy(),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			defer tt.server.Close()

			conn, err := constructTestConnector(tt.server.URL)
			assert.NilError(t, err)

			feedback, err := conn.EventRelayFeedback(t.Context(), tt.relayID)
			if tt.wantErr {
				assert.Assert(t, err != nil)
				assert.Assert(t, feedback == nil)

				return
			}

			assert.NilError(t, err)
			assert.DeepEqual(t, feedback, tt.expected)
		})
	}
}
