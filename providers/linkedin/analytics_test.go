package linkedin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

const (
	analyticsRowDay1 = `"pivotValues":["urn:li:sponsoredCampaign:11"],"dateRange":{` +
		`"start":{"year":2026,"month":1,"day":1},"end":{"year":2026,"month":1,"day":1}}`
	analyticsRowDay2 = `"pivotValues":["urn:li:sponsoredCampaign:11"],"dateRange":{` +
		`"start":{"year":2026,"month":1,"day":2},"end":{"year":2026,"month":1,"day":2}}`
)

func TestAdAnalyticsRead(t *testing.T) { // nolint:funlen
	t.Parallel()

	day := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 13, 30, 0, 0, time.UTC)
	}

	spend := connectors.Fields("costInLocalCurrency")

	tests := []testconn.TestCaseRead{
		{
			Name: "Requests daily campaign metrics by their LinkedIn names",
			Input: common.ReadParams{
				ObjectName: "adAnalytics",
				// The names may arrive in any case, but LinkedIn only accepts its own.
				Fields: connectors.Fields("costinlocalcurrency", "impressions", "dateRange"),
				Since:  day(2026, time.January, 1),
				Until:  day(2026, time.January, 2),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/rest/adAnalytics"),
					mockcond.Header(http.Header{
						"LinkedIn-Version":          []string{"202611"},
						"X-Restli-Protocol-Version": []string{"2.0.0"},
					}),
					mockcond.QueryParam("q", "analytics"),
					mockcond.QueryParam("pivot", "CAMPAIGN"),
					mockcond.QueryParam("timeGranularity", "DAILY"),
					mockcond.QueryParam("accounts", "List(urn:li:sponsoredAccount:514674276)"),
					mockcond.QueryParam("fields", "dateRange,pivotValues,costInLocalCurrency,impressions"),
					analyticsDates("2026-01-01", "2026-01-02"),
				},
				Then: mockserver.ResponseString(http.StatusOK,
					`{"elements":[{`+analyticsRowDay1+`,"costInLocalCurrency":"19.91","impressions":165}]}`),
			}.Server(),
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"costinlocalcurrency": "19.91",
						"impressions":         float64(165),
						"daterange":           analyticsDay(1),
					},
					Raw: map[string]any{
						"pivotValues":         []any{"urn:li:sponsoredCampaign:11"},
						"dateRange":           analyticsDay(1),
						"costInLocalCurrency": "19.91",
						"impressions":         float64(165),
					},
				}},
				Done: true,
			},
		},
		{
			Name: "Impressions are requested even when not selected, but not returned as a selected field",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: connectors.Fields("viralLikes"),
				Since: day(2026, time.January, 1), Until: day(2026, time.January, 2),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If:    mockcond.QueryParam("fields", "dateRange,pivotValues,viralLikes,impressions"),
				Then: mockserver.ResponseString(http.StatusOK,
					`{"elements":[{`+analyticsRowDay1+`,"viralLikes":0,"impressions":165}]}`),
			}.Server(),
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"virallikes": float64(0)},
					Raw: map[string]any{
						"pivotValues": []any{"urn:li:sponsoredCampaign:11"},
						"dateRange":   analyticsDay(1),
						"viralLikes":  float64(0),
						"impressions": float64(165),
					},
				}},
				Done: true,
			},
		},
		{
			Name: "Long date range is split, newest dates first",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend,
				Since: day(2026, time.January, 1), Until: day(2026, time.February, 15),
			},
			Server:     analyticsServer(analyticsDates("2026-01-17", "2026-02-15"), 1),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 1, NextPage: "2026-01-16/30"},
		},
		{
			Name: "Next page reads the remaining older dates",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend, NextPage: "2026-01-16/30",
				Since: day(2026, time.January, 1), Until: day(2026, time.February, 15),
			},
			Server:     analyticsServer(analyticsDates("2026-01-01", "2026-01-16"), 1),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 1, Done: true},
		},
		{
			Name: "Dates without ads do not end the read",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend,
				Since: day(2026, time.January, 1), Until: day(2026, time.February, 15),
			},
			Server:     analyticsServer(analyticsDates("2026-01-17", "2026-02-15"), 0),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 0, NextPage: "2026-01-16/30"},
		},
		{
			Name: "Response at the row limit is dropped and the next page has fewer dates",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend,
				Since: day(2026, time.January, 1), Until: day(2026, time.January, 30),
			},
			Server:     analyticsServer(analyticsDates("2026-01-01", "2026-01-30"), 15000),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 0, NextPage: "2026-01-30/15"},
		},
		{
			Name: "Fewer dates per page are kept for the following pages",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend, NextPage: "2026-01-30/15",
				Since: day(2026, time.January, 1), Until: day(2026, time.January, 30),
			},
			Server:     analyticsServer(analyticsDates("2026-01-16", "2026-01-30"), 7000),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 7000, NextPage: "2026-01-15/15"},
		},
		{
			Name: "Row limit reached only by the remaining metrics also drops the page",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: connectors.Fields(manyAnalyticsMetrics()...),
				Since: day(2026, time.January, 1), Until: day(2026, time.January, 30),
			},
			Server: mockserver.NewServer(func(w http.ResponseWriter, r *http.Request) {
				rows := 1
				if strings.Contains(r.URL.Query().Get("fields"), "videoViews") {
					rows = 15000
				}

				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, analyticsRows(rows))
			}),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 0, NextPage: "2026-01-30/15"},
		},
		{
			Name: "One day over the row limit fails instead of losing rows",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend,
				Since: day(2026, time.January, 1), Until: day(2026, time.January, 1),
			},
			Server:       analyticsServer(analyticsDates("2026-01-01", "2026-01-01"), 15000),
			ExpectedErrs: []error{testutils.StringError("adAnalytics has too many rows for a single day: 2026-01-01")},
		},
		{
			Name:  "Read without dates starts from today",
			Input: common.ReadParams{ObjectName: "adAnalytics", Fields: spend},
			Server: analyticsServer(analyticsDates(
				time.Now().UTC().AddDate(0, 0, -29).Format(time.DateOnly),
				time.Now().UTC().Format(time.DateOnly),
			), 1),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{Rows: 1, NextPage: common.NextPageToken(
				time.Now().UTC().AddDate(0, 0, -30).Format(time.DateOnly) + "/30")},
		},
		{
			Name: "Full history starts at the oldest date LinkedIn keeps",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend,
				NextPage: common.NextPageToken(
					time.Now().UTC().AddDate(-10, 0, 5).Format(time.DateOnly) + "/30"),
			},
			Server: analyticsServer(analyticsDates(
				time.Now().UTC().AddDate(-10, 0, 1).Format(time.DateOnly),
				time.Now().UTC().AddDate(-10, 0, 5).Format(time.DateOnly),
			), 1),
			Comparator: testconn.ComparatorPagination,
			Expected:   &common.ReadResult{Rows: 1, Done: true},
		},
		{
			Name: "Malformed next page token",
			Input: common.ReadParams{
				ObjectName: "adAnalytics", Fields: spend, NextPage: "100",
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrNextPageInvalid},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestAdsConnector(tt.Server)
			})
		})
	}
}

// LinkedIn returns at most 20 metrics per request, so a bigger selection takes several requests
// whose rows are joined back by campaign and day. Metrics that are 0 must be on the joined rows too.
func TestAdAnalyticsReadManyMetrics(t *testing.T) {
	t.Parallel()

	metrics := manyAnalyticsMetrics()

	server := mockserver.NewServer(func(w http.ResponseWriter, r *http.Request) {
		requested := strings.Split(r.URL.Query().Get("fields"), ",")
		if len(requested) > 20 {
			http.Error(w, "too many fields", http.StatusBadRequest)

			return
		}

		w.Header().Set("Content-Type", "application/json")

		// Only impressions has a value here. LinkedIn can return no rows when all requested metrics are 0.
		if !slices.Contains(requested, "impressions") {
			fmt.Fprint(w, `{"elements":[]}`)

			return
		}

		var values strings.Builder

		for _, field := range requested {
			switch {
			case field == "impressions":
				values.WriteString(`,"impressions":165`)
			case slices.Contains(metrics, field):
				fmt.Fprintf(&values, `,%q:0`, field)
			}
		}

		fmt.Fprintf(w, `{"elements":[{%s%s},{%s%s}]}`,
			analyticsRowDay1, values.String(), analyticsRowDay2, values.String())
	})
	defer server.Close()

	conn, err := constructTestAdsConnector(server)
	if err != nil {
		t.Fatal(err)
	}

	result, err := conn.Read(t.Context(), common.ReadParams{
		ObjectName: "adAnalytics",
		// revenueAttributionMetrics belongs to another LinkedIn finder and must not be requested.
		Fields: connectors.Fields(append(metrics, "revenueAttributionMetrics")...),
		Since:  time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		Until:  time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Data) != 2 {
		t.Fatalf("expected one row per day, got %d", len(result.Data))
	}

	for _, row := range result.Data {
		if len(row.Fields) != len(metrics) {
			t.Errorf("expected all %d metrics on the row, got %v", len(metrics), row.Fields)
		}
	}
}

// manyAnalyticsMetrics are more metrics than LinkedIn allows in one request.
func manyAnalyticsMetrics() []string {
	return []string{
		"actionClicks", "adUnitClicks", "cardClicks", "cardImpressions", "clicks", "commentLikes", "comments",
		"companyPageClicks", "costInLocalCurrency", "costInUsd", "follows", "fullScreenPlays", "headlineClicks",
		"impressions", "landingPageClicks", "likes", "oneClickLeads", "opens", "reactions", "sends", "shares",
		"totalEngagements", "videoViews",
	}
}

func analyticsServer(condition mockcond.Condition, rows int) *httptest.Server {
	return mockserver.Conditional{
		Setup: mockserver.ContentJSON(),
		If:    condition,
		Then:  mockserver.ResponseString(http.StatusOK, analyticsRows(rows)),
	}.Server()
}

// analyticsDates matches a request for exactly these dates, both included.
func analyticsDates(start, end string) mockcond.Condition {
	restliDate := func(date string) string {
		parsed, _ := time.Parse(time.DateOnly, date)

		return fmt.Sprintf("(year:%d,month:%d,day:%d)", parsed.Year(), parsed.Month(), parsed.Day())
	}

	return mockcond.QueryParam("dateRange", "(start:"+restliDate(start)+",end:"+restliDate(end)+")")
}

func analyticsDay(day int) map[string]any {
	date := map[string]any{"year": float64(2026), "month": float64(1), "day": float64(day)}

	return map[string]any{"start": date, "end": date}
}

// analyticsRows is a response with this many rows, each for its own campaign.
func analyticsRows(count int) string {
	rows := make([]string, count)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"pivotValues":["urn:li:sponsoredCampaign:%d"],"costInLocalCurrency":"1.5"}`, i)
	}

	return `{"elements":[` + strings.Join(rows, ",") + `]}`
}
