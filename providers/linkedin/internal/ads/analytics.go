package ads

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/linkedin/internal/shared"
	"github.com/spyzhov/ajson"
)

// Limits of the adAnalytics endpoint.
// https://learn.microsoft.com/en-us/linkedin/marketing/integrations/ads-reporting/ads-reporting?view=li-lms-2026-11
const (
	objectAdAnalytics = "adAnalytics"

	// LinkedIn returns at most 20 metrics per request. The docs don't say whether dateRange and
	// pivotValues count towards that, so leave room for them.
	analyticsMaxMetrics = 18

	// metricImpressions is added to every adAnalytics request, even when nobody selected it.
	// It looks unused, but don't remove it: without it, metrics that are 0 can go missing.
	//
	// When all the metrics in a request are 0, LinkedIn can return no rows at all instead of rows with zeros.
	// We saw this on a real ad account with the viral metrics. It matters because a big selection is split
	// over several requests and joined back into one row per campaign and day. If one of those requests
	// returns no rows, its metrics are missing from the joined row, and nobody can tell 0 from "not read".
	//
	// For example, for a campaign with 1202 impressions and no viral likes or shares on a day:
	//
	//	fields=viralLikes,viralShares              returns no rows, so both metrics are missing
	//	fields=viralLikes,viralShares,impressions  returns viralLikes 0, viralShares 0, impressions 1202
	//
	// We use impressions because an ad that ran on a day normally has some, so LinkedIn has a row to return.
	// When it isn't selected, it only shows up in the raw record, not in the selected fields.
	metricImpressions = "impressions"

	// LinkedIn returns at most 15,000 rows and has no pagination for this endpoint.
	analyticsMaxRows = 15000

	// LinkedIn keeps campaign performance data for 10 years.
	analyticsRetentionYears = 10

	// Dates per request. It must stay under 92 days, otherwise LinkedIn leaves out
	// approximateMemberReach and audiencePenetration.
	analyticsWindowDays = 30

	oneDay = 24 * time.Hour
)

var errTooManyAnalyticsRows = errors.New("linkedin: adAnalytics has too many rows for a single day")

// buildAnalyticsURLs returns the requests for one page. There is one URL, unless more metrics are selected
// than LinkedIn allows per request.
func (c *Adapter) buildAnalyticsURLs(params common.ReadParams) ([]string, error) {
	window, err := newAnalyticsWindow(params)
	if err != nil {
		return nil, err
	}

	var urls []string

	// One place per request is kept free for impressions.
	for metrics := range slices.Chunk(analyticsMetrics(params), analyticsMaxMetrics-1) {
		if !slices.Contains(metrics, metricImpressions) {
			metrics = append(metrics, metricImpressions)
		}

		url, err := c.constructURL(objectAdAnalytics)
		if err != nil {
			return nil, err
		}

		url.WithQueryParam("q", "analytics")
		url.WithQueryParam("pivot", "CAMPAIGN")
		url.WithQueryParam("timeGranularity", "DAILY")

		// LinkedIn needs the parentheses and commas of these params unencoded.
		url.WithUnencodedQueryParam("accounts", "List(urn%3Ali%3AsponsoredAccount%3A"+c.AdAccountId+")")
		url.WithUnencodedQueryParam("dateRange",
			"(start:"+restliDate(window.start())+",end:"+restliDate(window.end)+")")
		url.WithUnencodedQueryParam("fields", "dateRange,pivotValues,"+strings.Join(metrics, ","))

		urls = append(urls, url.String())
	}

	return urls, nil
}

// analyticsRecords returns one row per campaign and day.
func (c *Adapter) analyticsRecords(ctx context.Context, params common.ReadParams) common.NodeRecordsFunc {
	return func(body *ajson.Node) ([]*ajson.Node, error) {
		urls, err := c.buildAnalyticsURLs(params)
		if err != nil {
			return nil, err
		}

		if len(urls) == 1 {
			return common.MakeRecordsFunc("elements")(body)
		}

		// The body has the metrics of the first URL.
		return c.joinAnalyticsMetrics(ctx, body, urls[1:])
	}
}

// joinAnalyticsMetrics requests the remaining metrics and adds them to the rows with the same campaign and day.
func (c *Adapter) joinAnalyticsMetrics(ctx context.Context, body *ajson.Node, urls []string) ([]*ajson.Node, error) {
	extract := common.ExtractRecordsFromPath("elements")

	rows, err := extract(body)
	if err != nil {
		return nil, err
	}

	rowKey := func(row map[string]any) string {
		return fmt.Sprint(row["pivotValues"], row["dateRange"])
	}

	index := make(map[string]map[string]any, len(rows))
	for _, row := range rows {
		index[rowKey(row)] = row
	}

	for _, url := range urls {
		response, err := c.JSONHTTPClient().Get(ctx, url,
			common.Header{Key: "LinkedIn-Version", Value: shared.LinkedInVersion},
			common.Header{Key: "X-Restli-Protocol-Version", Value: shared.ProtocolVersion},
		)
		if err != nil {
			return nil, err
		}

		body, ok := response.Body()
		if !ok {
			return nil, common.ErrEmptyJSONHTTPResponse
		}

		moreRows, err := extract(body)
		if err != nil {
			return nil, err
		}

		for _, row := range moreRows {
			if known, found := index[rowKey(row)]; found {
				maps.Copy(known, row)

				continue
			}

			index[rowKey(row)] = row
			rows = append(rows, row)
		}
	}

	return datautils.ForEachWithErr(rows, jsonquery.Convertor.NodeFromMap)
}

// nextAnalyticsPage returns the token for the dates before this page.
func nextAnalyticsPage(params common.ReadParams) (string, error) {
	window, err := newAnalyticsWindow(params)
	if err != nil {
		return "", err
	}

	if !window.start().After(window.oldest) {
		return "", nil
	}

	return analyticsPageToken(window.start().AddDate(0, 0, -1), window.days), nil
}

// dropIncompleteAnalytics handles a page that reached LinkedIn's row limit, meaning that some rows are missing.
// It drops the page, and the next page reads the newest half of the same dates.
func dropIncompleteAnalytics(
	params common.ReadParams, body *ajson.Node, records []*ajson.Node,
) ([]*ajson.Node, string, error) {
	if len(records) < analyticsMaxRows {
		nextPage, err := makeNextRecord(params)(body)

		return records, nextPage, err
	}

	window, err := newAnalyticsWindow(params)
	if err != nil {
		return nil, "", err
	}

	days := int(window.end.Sub(window.start())/oneDay) + 1
	if days == 1 {
		return nil, "", fmt.Errorf("%w: %s", errTooManyAnalyticsRows, window.end.Format(time.DateOnly))
	}

	return nil, analyticsPageToken(window.end, days/2), nil //nolint:mnd
}

// analyticsMetrics returns the selected metrics, sorted and spelled the way LinkedIn expects them.
func analyticsMetrics(params common.ReadParams) []string {
	names := make(map[string]string)
	for name := range schemas.Modules[providers.ModuleLinkedInAds].Objects[objectAdAnalytics].Fields {
		names[strings.ToLower(name)] = name
	}

	metrics := make(map[string]struct{})

	for field := range params.Fields {
		switch name := strings.ToLower(field); name {
		case "", "id", "daterange", "pivotvalues":
			// Not metrics. The dates and the campaign are always requested.
		case "revenueattributionmetrics":
			// Only the attributedRevenueMetrics finder has it.
		default:
			if known, ok := names[name]; ok {
				field = known
			}

			metrics[url.QueryEscape(field)] = struct{}{}
		}
	}

	if len(metrics) == 0 {
		return []string{metricImpressions}
	}

	return slices.Sorted(maps.Keys(metrics))
}

func restliDate(date time.Time) string {
	return fmt.Sprintf("(year:%d,month:%d,day:%d)", date.Year(), date.Month(), date.Day())
}

// analyticsWindow is the range of dates that one page covers.
type analyticsWindow struct {
	oldest time.Time // the oldest date of the whole read
	end    time.Time // the newest date of this page
	days   int       // how many dates this page has at most
}

// newAnalyticsWindow finds the dates to read. LinkedIn dates are whole UTC days, both ends included.
//
// LinkedIn has no page token for adAnalytics, so we make our own in analyticsPageToken. It passes two
// values from one page to the next: "<newest date still to read>/<days per page>".
// For example, "2026-01-16/30" means the next page ends on 2026-01-16 and covers up to 30 days.
func newAnalyticsWindow(params common.ReadParams) (analyticsWindow, error) {
	since, until := readhelper.PairedDateWindow(params.Since, params.Until)

	window := analyticsWindow{
		oldest: utcDay(since),
		end:    utcDay(until),
		days:   analyticsWindowDays,
	}

	// LinkedIn rejects dates older than the data it keeps.
	// The extra day keeps the start inside that limit, because the docs don't say if the exact day is allowed.
	limit := utcDay(time.Now()).AddDate(-analyticsRetentionYears, 0, 1)
	if window.oldest.Before(limit) {
		window.oldest = limit
	}

	if params.NextPage == "" {
		return window, nil
	}

	// Split our token, for example "2026-01-16/30", into the end date and the days per page.
	end, days, _ := strings.Cut(params.NextPage.String(), "/")

	var err error

	if window.end, err = time.Parse(time.DateOnly, end); err != nil {
		return window, fmt.Errorf("%w: %q", common.ErrNextPageInvalid, params.NextPage)
	}

	if window.days, err = strconv.Atoi(days); err != nil || window.days < 1 {
		return window, fmt.Errorf("%w: %q", common.ErrNextPageInvalid, params.NextPage)
	}

	return window, nil
}

func (w analyticsWindow) start() time.Time {
	start := w.end.AddDate(0, 0, 1-w.days)
	if start.Before(w.oldest) {
		return w.oldest
	}

	return start
}

// analyticsPageToken is read by newAnalyticsWindow.
func analyticsPageToken(end time.Time, days int) string {
	return end.Format(time.DateOnly) + "/" + strconv.Itoa(days)
}

func utcDay(t time.Time) time.Time {
	return t.UTC().Truncate(oneDay)
}
