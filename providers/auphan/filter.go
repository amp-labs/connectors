package auphan

import (
	"maps"
	"time"

	"github.com/amp-labs/connectors/common"
)

// reportWindowDays is how many days one call of a read without Since covers.
//
// Auphan stops a report that needs more than 128 MB of memory (VALIDATION_ERROR). A read without
// Since asks for the whole history, and in one call that went over the limit for a store's sales.
// So a read without Since walks the history in windows, one window per page, like the BigQuery
// connector's backfill.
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

// currentReportWindow finds the date range this call of a dated report reads.
func (c *Connector) currentReportWindow(params common.ReadParams) (reportWindow, error) {
	// A read with Since is an incremental read, which covers a short range. It is read in one call,
	// from Since to Until. Without Until, Auphan reads through today.
	if !params.Since.IsZero() {
		window := reportWindow{from: c.storeTime(params.Since)}
		if !params.Until.IsZero() {
			window.to = c.storeTime(params.Until)
		}

		return window, nil
	}

	// A read without Since gets the whole history. Auphan reads a missing date_from as the start of
	// today, so the first window starts at 2000-01-01, a date on the store's clock.
	from := time.Date(2000, time.January, 1, 0, 0, 0, 0, c.location)

	// After the first call, NextPage holds where this window starts.
	if params.NextPage != "" {
		start, err := time.Parse(time.RFC3339, params.NextPage.String())
		if err != nil {
			return reportWindow{}, err
		}

		from = c.storeTime(start)
	}

	// The next window starts reportWindowDays later, at midnight on the store's clock.
	nextStart := from.AddDate(0, 0, reportWindowDays)

	// The read stops at Until, or now when there is no Until.
	end := time.Now()
	if !params.Until.IsZero() {
		end = params.Until
	}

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
func (c *Connector) reportNextPage(params common.ReadParams) (string, error) {
	// A report without a date range is read whole, in one call.
	if objectCategoryReport[params.ObjectName].dateLayout == "" {
		return "", nil
	}

	window, err := c.currentReportWindow(params)
	if err != nil {
		return "", err
	}

	return window.nextPage, nil
}
