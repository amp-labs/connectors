package apollo

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestRead(t *testing.T) { // nolint:funlen,gocognit,cyclop
	t.Parallel()

	zeroRecords := testutils.DataFromFile(t, "empty.json")
	sequencesResponse := testutils.DataFromFile(t, "sequences.json")

	tests := []testconn.TestCaseRead{
		{
			Name:         "Object Name is required",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is required",
			Input:        common.ReadParams{ObjectName: "deals"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:  "Timeout sent as 422 is retryable",
			Input: common.ReadParams{ObjectName: "sequences", Fields: connectors.Fields("id")},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusUnprocessableEntity,
					`{"error":"Something's wrong with your API request. Connection timed out"}`),
			}.Server(),
			ExpectedErrs: []error{common.ErrRetryable},
		},
		{
			Name:  "Other 422 is a caller error",
			Input: common.ReadParams{ObjectName: "sequences", Fields: connectors.Fields("id")},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusUnprocessableEntity,
					`{"error":"Invalid parameter"}`),
			}.Server(),
			ExpectedErrs: []error{common.ErrCaller},
		},
		{
			Name:  "Zero records response",
			Input: common.ReadParams{ObjectName: "opportunity_stages", Fields: connectors.Fields("assistant")},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusOK, string(zeroRecords)),
			}.Server(),
			Expected:     &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true},
			ExpectedErrs: nil,
		},
		{
			Name: "Successfully Read Sequences",
			Input: common.ReadParams{
				ObjectName: "sequences",
				Fields:     connectors.Fields("id", "name", "archived"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.Path("/v1/emailer_campaigns/search"),
				Then:  mockserver.ResponseString(http.StatusOK, string(sequencesResponse)),
			}.Server(),
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"id":       "66e9e215ece19801b219997f",
						"name":     "Target Copywriting Clients in Dublin",
						"archived": false,
					},
					Raw: map[string]any{
						"id":                           "66e9e215ece19801b219997f",
						"name":                         "Target Copywriting Clients in Dublin",
						"archived":                     false,
						"created_at":                   "2024-09-17T20:09:57.837Z",
						"emailer_schedule_id":          "6095a711bd01d100a506d52a",
						"max_emails_per_day":           nil,
						"user_id":                      "66302798d03b9601c7934ebf",
						"same_account_reply_policy_cd": nil,
					},
					Id: "66e9e215ece19801b219997f",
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
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
