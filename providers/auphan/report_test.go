package auphan

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

// reportBody is a payments request with the given filters, plus the defaults payments always sends.
func reportBody(filters string) string {
	filters = strings.Replace(filters, "{", `{"status": [2], "remove_cash_change": 1, "net_cash_deducts_tips": 1, `, 1)

	return `{"store_id": 73921, "params": {"type": "payments", "columns": ["payment"], "filters": ` + filters + `}}`
}

func TestReadReportFilters(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseEmpty := testutils.DataFromFile(t, "payments-empty.json")
	marchMid := time.Date(2000, 3, 15, 0, 0, 0, 0, time.UTC)
	done := &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, Done: true}

	// A read without Since is not done after its first window, even when that window is empty
	// (every response here is empty): NextPage is where the next window starts.
	nextPage := func(start string) *common.ReadResult {
		return &common.ReadResult{Rows: 0, Data: []common.ReadResultRow{}, NextPage: common.NextPageToken(start)}
	}

	// Midnight today, so a window that starts here is the last one of a read without Until.
	today := time.Now().UTC().Truncate(24 * time.Hour)

	tests := []struct {
		testconn.TestCaseRead

		metadata map[string]string
	}{
		{
			Name: "Since and Until 30 days or less apart are sent as the date range, in one call",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Since: time.Date(2000, 3, 1, 0, 0, 0, 0, time.UTC), Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2000-03-01 00:00:00", "date_to": "2000-03-15 00:00:00"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			// A scheduled read that fell behind gets a long Since. One call for the whole gap could go
			// over Auphan's 128 MB limit, so it is read in 30 day windows too.
			Name: "A Since range longer than 30 days is read in 30 day windows",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Since: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2000-01-01 00:00:00", "date_to": "2000-01-30 23:59:59"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: nextPage("2000-01-31T00:00:00Z"),
		},
		{
			Name: "Without Until no date_to is sent, so Auphan reads through today",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"), Since: today,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date", "date_from": "` +
					today.Format(time.DateTime) + `"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			// An install's 1 record sample read has no Since. Reading the whole history in one call
			// went over Auphan's 128 MB report limit for sales, so it reads the first window only.
			Name: "Without Since the read starts at 2000-01-01, 30 days per call",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"), PageSize: 1,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2000-01-01 00:00:00", "date_to": "2000-01-30 23:59:59"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: nextPage("2000-01-31T00:00:00Z"),
		},
		{
			Name: "A later window starts at NextPage, and the last window stops at Until",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"), Until: marchMid,
				NextPage: "2000-03-01T00:00:00Z",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2000-03-01 00:00:00", "date_to": "2000-03-15 00:00:00"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "Without Since or Until the last window sends no date_to, so Auphan reads through today",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				NextPage: common.NextPageToken(today.Format(time.RFC3339)),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date", "date_from": "` +
					today.Format(time.DateTime) + `"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "A report's required filters are sent, and it gets no selection when it has none",
			Input: common.ReadParams{
				ObjectName: "attendance", Fields: connectors.Fields("employee"), Since: marchMid, Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "attendance", "columns": ["employee"],
					"filters": {"status": [4], "date_from": "2000-03-15 00:00:00", "date_to": "2000-03-15 00:00:00"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "Sales sends its status filter and asks for products and gift cards",
			Input: common.ReadParams{
				ObjectName: "sales", Fields: connectors.Fields("net_sales"), Since: marchMid, Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "sales", "columns": ["net_sales"],
					"filters": {"selection": "close_date", "status": [1], "item_type": [1, 2],
					"date_from": "2000-03-15 00:00:00", "date_to": "2000-03-15 00:00:00"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "Invoices sends the default status Auphan does not apply by itself",
			Input: common.ReadParams{
				ObjectName: "invoices", Fields: connectors.Fields("total"), Since: marchMid, Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "invoices", "columns": ["total"],
					"filters": {"selection": "close_date", "status": [2],
					"date_from": "2000-03-15 00:00:00", "date_to": "2000-03-15 00:00:00"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "A report on dates gets date-only bounds",
			Input: common.ReadParams{
				ObjectName: "salerules", Fields: connectors.Fields("salerule_name"),
				Since: marchMid, Until: marchMid.AddDate(0, 0, 1),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "salerules", "columns": ["salerule_name"],
					"filters": {"date_from": "2000-03-15", "date_to": "2000-03-16"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			// With the windows starting at 10:00, both calls would send the day they meet on.
			Name: "A date only report with Since partway through a day starts its windows at midnight",
			Input: common.ReadParams{
				ObjectName: "salerules", Fields: connectors.Fields("salerule_name"),
				Since: time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC), Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "salerules", "columns": ["salerule_name"],
					"filters": {"date_from": "2000-01-01", "date_to": "2000-01-30"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: nextPage("2000-01-31T00:00:00Z"),
		},
		{
			Name: "A report without a date range gets no dates, even with Since",
			Input: common.ReadParams{
				ObjectName: "usergroups", Fields: connectors.Fields("name"), Since: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "usergroups", "columns": ["name"],
					"filters": {}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "The 2000-01-01 default and the next window are on the store's clock",
			Input: common.ReadParams{
				ObjectName: "salerules", Fields: connectors.Fields("salerule_name"), Until: marchMid,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(`{"store_id": 73921, "params": {"type": "salerules", "columns": ["salerule_name"],
					"filters": {"date_from": "2000-01-01", "date_to": "2000-01-30"}}}`),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: nextPage("2000-01-31T00:00:00-08:00"),
			metadata: map[string]string{"timezone": "America/Los_Angeles"},
		},
		{
			// Clocks go back on 2026-11-01. The window still ends one second before the next store
			// midnight, so no hour is skipped or read twice.
			Name: "A window across a DST change ends at the store's midnight",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Until:    time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
				NextPage: "2026-10-15T00:00:00-07:00",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2026-10-15 00:00:00", "date_to": "2026-11-13 23:59:59"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: nextPage("2026-11-14T00:00:00-08:00"),
			metadata: map[string]string{"timezone": "America/Los_Angeles"},
		},
		{
			Name: "UTC times are sent as the store's local day",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Since: time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC),
				Until: time.Date(2026, 11, 6, 7, 59, 59, 0, time.UTC),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2026-11-05 00:00:00", "date_to": "2026-11-05 23:59:59"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
			metadata: map[string]string{"timezone": "America/Los_Angeles"},
		},
		{
			Name: "Without a timezone, times are sent in UTC",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Since: time.Date(2026, 11, 5, 0, 0, 0, 0, time.FixedZone("EST", -5*60*60)),
				Until: time.Date(2026, 11, 6, 0, 0, 0, 0, time.FixedZone("EST", -5*60*60)),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.Body(reportBody(`{"selection": "close_date",
					"date_from": "2026-11-05 05:00:00", "date_to": "2026-11-06 05:00:00"}`)),
				Then: mockserver.Response(http.StatusOK, responseEmpty),
			}.Server(),
			Expected: done,
		},
		{
			Name: "Since after Until is rejected",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Since: marchMid, Until: marchMid.Add(-time.Hour),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrSinceUntilChronOrder},
		},
		{
			Name: "Until before 2000-01-01 without Since is rejected",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"),
				Until: time.Date(1999, 6, 1, 0, 0, 0, 0, time.UTC),
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrSinceUntilChronOrder},
		},
		{
			Name: "A NextPage that is not a time is rejected",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"), NextPage: "3",
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrNextPageInvalid},
		},
		{
			Name: "A NextPage before the read's start is rejected",
			Input: common.ReadParams{
				ObjectName: "payments", Fields: connectors.Fields("payment"), NextPage: "1990-01-01T00:00:00Z",
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrNextPageInvalid},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnectorWithMetadata(tt.Server, tt.metadata)
			})
		})
	}
}

func TestInvalidTimezone(t *testing.T) {
	t.Parallel()

	_, err := NewConnector(common.ConnectorParams{
		AuthenticatedClient: mockutils.NewClient(),
		Workspace:           "73921",
		Metadata:            map[string]string{"timezone": "Mars/Olympus_Mons"},
	})
	if !errors.Is(err, errInvalidTimezone) {
		t.Fatalf("expected errInvalidTimezone, got %v", err)
	}
}
