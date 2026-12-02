package auphan

import (
	"maps"
	"time"

	"github.com/amp-labs/connectors/common"
)

// reportWindow is the part of a read's date range that one report call reads.
//
// Auphan stops a report that needs more than 128 MB of memory (VALIDATION_ERROR). Reading a long
// range in one call can hit that: a store's whole sales history did. So a dated report is read one
// store day per page. Each call reads from where the read is to the end of that store day, and
// NextPage says where the next day starts.
type reportWindow struct {
	from time.Time

	// to is the last second this call reads. It is zero on the last call of a read without Until:
	// then no date_to is sent and Auphan reads through today.
	to time.Time

	// nextPage is where the next call starts, written as RFC 3339. It is empty on the last call.
	nextPage string
}

// currentReportWindow finds the store day this call of a dated report reads.
func (c *Connector) currentReportWindow(params common.ReadParams) (reportWindow, error) {
	// Auphan reads a missing date_from as the start of today, so a read without Since starts at
	// 2000-01-01 to get the whole history. It is a date on the store's clock.
	from := time.Date(2000, time.January, 1, 0, 0, 0, 0, c.location)
	if !params.Since.IsZero() {
		from = c.storeTime(params.Since)
	}

	// After the first call, NextPage holds where this call starts.
	if params.NextPage != "" {
		start, err := time.Parse(time.RFC3339, params.NextPage.String())
		if err != nil {
			return reportWindow{}, err
		}

		from = c.storeTime(start)
	}

	// The next call starts at the midnight after from, on the store's clock.
	nextDay := time.Date(from.Year(), from.Month(), from.Day()+1, 0, 0, 0, 0, c.location)

	// The read stops at Until, or now when there is no Until.
	end := time.Now()
	if !params.Until.IsZero() {
		end = params.Until
	}

	// The read ends before the next day starts, so this is the last call.
	if !nextDay.Before(end) {
		window := reportWindow{from: from}

		// Without Until no date_to is sent, so Auphan reads through today.
		if !params.Until.IsZero() {
			window.to = c.storeTime(params.Until)
		}

		return window, nil
	}

	return reportWindow{
		from: from,
		// date_to includes the second it names, so stop one second before the next day.
		to:       nextDay.Add(-time.Second),
		nextPage: nextDay.Format(time.RFC3339),
	}, nil
}

// reportFilters builds the "filters" object of a report request: the report's always-sent filters,
// then date_from and date_to for the store day this call reads.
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
