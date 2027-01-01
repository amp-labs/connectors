package ads

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/linkedin/internal/shared"
)

// Limits of the adAnalytics endpoint.
// https://learn.microsoft.com/en-us/linkedin/marketing/integrations/ads-reporting/ads-reporting?view=li-lms-2026-11
const (
	objectAdAnalytics = "adAnalytics"

	// LinkedIn returns at most 20 metrics per request. The docs don't say whether dateRange and
	// pivotValues count towards that, so leave room for them.
	analyticsMaxMetrics = 18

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

// readAnalytics returns one row per campaign and day. The newest dates come first.
// LinkedIn has no pagination for adAnalytics, so a page is a range of dates.
func (c *Adapter) readAnalytics(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	window, err := newAnalyticsWindow(params)
	if err != nil {
		return nil, err
	}

	records, complete, err := c.fetchAnalytics(ctx, window, params)
	for err == nil && !complete {
		if window.start().Equal(window.end) {
			return nil, fmt.Errorf("%w: %s", errTooManyAnalyticsRows, window.end.Format(time.DateOnly))
		}

		window = window.halve()
		records, complete, err = c.fetchAnalytics(ctx, window, params)
	}

	if err != nil {
		return nil, err
	}

	rows, err := common.GetMarshaledData(records, params.Fields.List())
	if err != nil {
		return nil, err
	}

	// A window may have no rows while older ones do, so only the dates decide when the read is done.
	nextPage := window.nextPage()

	return &common.ReadResult{
		Rows:     int64(len(rows)),
		Data:     rows,
		NextPage: nextPage,
		Done:     nextPage == "",
	}, nil
}

// fetchAnalytics requests all selected metrics for the window and joins them by campaign and day.
// It reports false when LinkedIn reached its row limit, meaning that some rows are missing.
func (c *Adapter) fetchAnalytics(
	ctx context.Context, window analyticsWindow, params common.ReadParams,
) ([]map[string]any, bool, error) {
	var requests []common.BatchRequest

	for metrics := range slices.Chunk(analyticsMetrics(params), analyticsMaxMetrics) {
		request, err := c.buildAnalyticsRequest(window, metrics)
		if err != nil {
			return nil, false, err
		}

		requests = append(requests, *request)
	}

	responses, err := c.JSONHTTPClient().DoBatch(ctx, requests)
	if err != nil {
		return nil, false, err
	}

	var (
		records []map[string]any
		index   = make(map[string]map[string]any)
	)

	for _, response := range responses {
		elements, err := analyticsElements(response)
		if err != nil {
			return nil, false, err
		}

		if len(elements) >= analyticsMaxRows {
			return nil, false, nil
		}

		for _, element := range elements {
			key := fmt.Sprint(element["pivotValues"], element["dateRange"])

			if record, found := index[key]; found {
				maps.Copy(record, element)

				continue
			}

			index[key] = element
			records = append(records, element)
		}
	}

	return records, true, nil
}

func analyticsElements(response common.BatchResponse) ([]map[string]any, error) {
	if response.Err != nil {
		return nil, response.Err
	}

	body, ok := response.Response.Body()
	if !ok {
		return nil, common.ErrEmptyJSONHTTPResponse
	}

	return common.ExtractRecordsFromPath("elements")(body)
}

func (c *Adapter) buildAnalyticsRequest(window analyticsWindow, metrics []string) (*common.BatchRequest, error) {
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

	return &common.BatchRequest{
		Method: http.MethodGet,
		URL:    url.String(),
		Headers: []common.Header{
			{Key: "LinkedIn-Version", Value: shared.LinkedInVersion},
			{Key: "X-Restli-Protocol-Version", Value: shared.ProtocolVersion},
		},
	}, nil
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
		return []string{"impressions"}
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
// LinkedIn has no page token for adAnalytics, so we make our own in nextPage. It passes two values
// from one page to the next: "<newest date still to read>/<days per page>".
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

// halve keeps the newest half of the dates.
func (w analyticsWindow) halve() analyticsWindow {
	dates := int(w.end.Sub(w.start())/oneDay) + 1
	w.days = dates / 2 //nolint:mnd

	return w
}

// nextPage is the newest date still to read and the days per page, for example "2026-01-16/30".
func (w analyticsWindow) nextPage() common.NextPageToken {
	if !w.start().After(w.oldest) {
		return ""
	}

	return common.NextPageToken(w.start().AddDate(0, 0, -1).Format(time.DateOnly) + "/" + strconv.Itoa(w.days))
}

func utcDay(t time.Time) time.Time {
	return t.UTC().Truncate(oneDay)
}
