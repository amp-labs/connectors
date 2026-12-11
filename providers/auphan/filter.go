package auphan

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"time"

	"github.com/amp-labs/connectors/common"
)

// reportWindowDays is the most days one report call covers.
//
// Auphan stops a report that needs more than 128 MB of memory (VALIDATION_ERROR). A read without
// Since asks for the whole history, and in one call that went over the limit for a store's sales.
// So a long read walks its range in windows, one window per page, like the BigQuery connector's
// backfill. A read of 30 days or less, like a daily incremental read, is still one call.
const reportWindowDays = 30

// reportWindow is the part of a read's date range that one report call reads.
type reportWindow struct {
	from time.Time

	// to is the last second this call reads. It is zero on the last call of a read without Until:
	// then no date_to is sent and Auphan reads through today.
	to time.Time

	// nextPage is where the next call starts, written as RFC 3339. It is empty on the last call.
	nextPage string
}

// firstWindowStart is where a read starts: Since, or 2000-01-01 without Since.
func (c *Connector) firstWindowStart(params common.ReadParams) time.Time {
	// Auphan reads a missing date_from as the start of today, so a read without Since starts at
	// 2000-01-01 to get the whole history. It is a date on the store's clock.
	if params.Since.IsZero() {
		return time.Date(2000, time.January, 1, 0, 0, 0, 0, c.location)
	}

	since := c.storeTime(params.Since)

	// A date only report (salerules) sends Since's day without the time, so the first call already reads
	// that whole day. The windows start at that day's midnight too, so they meet at midnight. If they met
	// partway through a day, that day would be sent in two calls and its rows returned twice.
	if objectCategoryReport[params.ObjectName].dateLayout == time.DateOnly {
		return time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, c.location)
	}

	return since
}

// currentReportWindow finds the date range this call of a dated report reads.
func (c *Connector) currentReportWindow(params common.ReadParams) (reportWindow, error) {
	first := c.firstWindowStart(params)

	// The read stops at Until, or now when there is no Until.
	end := time.Now()
	if !params.Until.IsZero() {
		end = params.Until
	}

	// Without Since the read starts at 2000-01-01, so an earlier Until leaves nothing to read.
	// It is the same mistake as Since after Until.
	if !params.Until.IsZero() && params.Until.Before(first) {
		return reportWindow{}, fmt.Errorf("%w: Until %s is before the first report date %s",
			common.ErrSinceUntilChronOrder, params.Until.Format(time.RFC3339), first.Format(time.RFC3339))
	}

	from := first

	// After the first call, NextPage holds where this window starts.
	if params.NextPage != "" {
		start, err := time.Parse(time.RFC3339, params.NextPage.String())
		if err != nil {
			return reportWindow{}, fmt.Errorf("%w: %q: %w", common.ErrNextPageInvalid, params.NextPage, err)
		}

		// A token this connector made is a window start inside the read's range. Anything else
		// would read days the read never asked for.
		if start.Before(first) || !start.Before(end) {
			return reportWindow{}, fmt.Errorf("%w: %q is outside the read's date range",
				common.ErrNextPageInvalid, params.NextPage)
		}

		from = c.storeTime(start)
	}

	// The next window starts reportWindowDays later, at the same time on the store's clock.
	nextStart := from.AddDate(0, 0, reportWindowDays)

	// The read ends inside this window, so this is the last call.
	if !nextStart.Before(end) {
		window := reportWindow{from: from}

		// Without Until no date_to is sent, so Auphan reads through today.
		if !params.Until.IsZero() {
			window.to = c.storeTime(params.Until)
		}

		return window, nil
	}

	return reportWindow{
		from: from,
		// date_to includes the second it names, so stop one second before the next window.
		to:       nextStart.Add(-time.Second),
		nextPage: nextStart.Format(time.RFC3339),
	}, nil
}

// reportFilters builds the "filters" object of a report request: the report's always-sent filters,
// then date_from and date_to for the range this call reads.
func (c *Connector) reportFilters(params common.ReadParams, report reportPayload) (map[string]any, error) {
	filters := map[string]any{}
	maps.Copy(filters, report.filters)

	// A report without a date range takes no dates at all.
	if report.dateLayout == "" {
		return filters, nil
	}

	window, err := c.currentReportWindow(params)
	if err != nil {
		return nil, err
	}

	filters["date_from"] = window.from.Format(report.dateLayout)

	// The last call of a read without Until has no end, so Auphan reads through today.
	if !window.to.IsZero() {
		filters["date_to"] = window.to.Format(report.dateLayout)
	}

	return filters, nil
}

// reportNextPage is where the next call of a report read starts, or "" when the read is done.
func (c *Connector) reportNextPage(params common.ReadParams, request *http.Request) (string, error) {
	// A report without a date range is read whole, in one call.
	if objectCategoryReport[params.ObjectName].dateLayout == "" {
		return "", nil
	}

	// A call that sent no date_to read through today, so the read is done. This looks at the
	// request that was sent instead of working the window out again: if midnight passed while
	// Auphan was answering, a fresh look at the clock could see one more window and read it twice.
	sentDateTo, err := requestSentDateTo(request)
	if err != nil {
		return "", err
	}

	if !sentDateTo {
		return "", nil
	}

	window, err := c.currentReportWindow(params)
	if err != nil {
		return "", err
	}

	return window.nextPage, nil
}

// requestSentDateTo tells whether a report request sent date_to in its filters.
func requestSentDateTo(request *http.Request) (bool, error) {
	body, err := request.GetBody()
	if err != nil {
		return false, err
	}
	defer body.Close()

	var sent struct {
		Params struct {
			Filters map[string]any `json:"filters"`
		} `json:"params"`
	}

	err = json.NewDecoder(body).Decode(&sent)
	if err != nil {
		return false, err
	}

	_, ok := sent.Params.Filters["date_to"]

	return ok, nil
}
