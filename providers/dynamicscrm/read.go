package dynamicscrm

import (
	"context"
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
)

// modifiedOnField is the timestamp of the last change of a record, used for incremental reads.
const modifiedOnField = "modifiedon"

// incrementalObjects lists the objects read incrementally by modifiedOnField.
// Not every table has the field (link tables such as `accountleadscollection` don't),
// so other objects are always read in full.
var incrementalObjects = datautils.NewStringSet( // nolint:gochecknoglobals
	"accounts",
	"contacts",
	"leads",
	"opportunities",
	"systemusers",
)

// Read
// Microsoft API supports other capabilities like filtering, grouping,
// and sorting which we can potentially tap into later.
//
// nolint:lll
// See https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/query-data-web-api#odata-query-options
func (c *Connector) Read(ctx context.Context, config common.ReadParams) (*common.ReadResult, error) {
	if err := config.ValidateParams(true); err != nil {
		return nil, err
	}

	url, err := c.buildReadURL(config)
	if err != nil {
		return nil, err
	}

	// always include annotations header
	// response will describe enums, foreign relationship, etc.
	rsp, err := c.Client.Get(ctx, url.String(), newPaginationHeader(DefaultPageSize), common.Header{
		Key:   "Prefer",
		Value: `odata.include-annotations="*"`,
	})
	if err != nil {
		return nil, err
	}

	return common.ParseResult(
		rsp,
		getRecords,
		getNextRecordsURL,
		common.GetMarshaledData,
		config.Fields,
	)
}

func (c *Connector) buildReadURL(config common.ReadParams) (*urlbuilder.URL, error) {
	if len(config.NextPage) != 0 {
		// Next page
		return constructURL(config.NextPage.String())
	}

	// First page
	url, err := c.getURL(config.ObjectName)
	if err != nil {
		return nil, err
	}

	fields := config.Fields.List()
	if len(fields) != 0 {
		url.WithQueryParam("$select", strings.Join(fields, ","))
	}

	if filter := timeFilter(config); filter != "" {
		url.WithQueryParam("$filter", filter)
	}

	return url, nil
}

// timeFilter returns the `$filter` expression that limits an incremental read to records
// modified after Since and up to and including Until. It is empty when neither is set,
// or when the object is not read incrementally.
//
// https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/query/filter-rows
func timeFilter(config common.ReadParams) string {
	if !incrementalObjects.Has(config.ObjectName) {
		return ""
	}

	conditions := make([]string, 0, 2) // nolint:mnd

	if !config.Since.IsZero() {
		conditions = append(conditions, modifiedOnField+" gt "+datautils.Time.FormatRFC3339inUTC(config.Since))
	}

	if !config.Until.IsZero() {
		conditions = append(conditions, modifiedOnField+" le "+datautils.Time.FormatRFC3339inUTC(config.Until))
	}

	return strings.Join(conditions, " and ")
}

func newPaginationHeader(pageSize int) common.Header {
	return common.Header{
		Key:   "Prefer",
		Value: fmt.Sprintf("odata.maxpagesize=%v", pageSize),
	}
}
