package dynamicscrm

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/searchhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
)

// RawFilterTypeOData is the raw filter type Search accepts:
// an OData `$filter` expression, sent to the Web API as is.
const RawFilterTypeOData = "odata"

// ODataFilter is the raw filter of Search: an OData `$filter` expression.
type ODataFilter struct {
	Expression string
}

// RawFilterType returns RawFilterTypeOData.
func (ODataFilter) RawFilterType() string {
	return RawFilterTypeOData
}

// FromFilter accepts a non-blank string expression. The Web API checks the expression when the query runs.
func (ODataFilter) FromFilter(filter any) (ODataFilter, error) {
	expression, err := common.StringFilterValue(filter)
	if err != nil {
		return ODataFilter{}, err
	}

	return ODataFilter{Expression: expression}, nil
}

// objectIdFields names the primary key of each object that can be searched, which becomes the identifier of a row.
var objectIdFields = datautils.Map[string, string]{ // nolint:gochecknoglobals
	"contacts":  "contactid",
	"incidents": "incidentid",
}

// Search looks up contacts and cases (`incidents`).
//
// The filter is either a list of equality field filters, joined by `and`, or a raw OData `$filter` expression.
// Any field can be filtered on, including lookups as `_<name>_value`. The Web API rejects unknown fields
// and values of the wrong type, such as an identifier that is not a GUID.
// A filter that matches nothing produces an empty result. Strings match case-insensitively,
// formatting is not normalized: a phone stored as `614-555-0123` is not found by `6145550123`.
//
// https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/query/filter-rows
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if !objectIdFields.Has(params.ObjectName) {
		return nil, common.ErrOperationNotSupportedForObject
	}

	searchURL, err := c.buildSearchURL(params)
	if err != nil {
		return nil, err
	}

	pageSize := searchhelper.PageSizeUpTo(params, DefaultPageSize)

	rsp, err := c.Client.Get(ctx, searchURL.String(), newPaginationHeader(int(pageSize)), common.Header{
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
		readhelper.MakeGetMarshaledDataWithId(readhelper.NewIdField(objectIdFields[params.ObjectName])),
		params.Fields,
	)
}

// buildSearchURL returns the URL of the next page, or of the first page of records matching the filter.
func (c *Connector) buildSearchURL(params *common.SearchParams) (*urlbuilder.URL, error) {
	if len(params.NextPage) != 0 {
		return constructURL(params.NextPage.String())
	}

	filter, err := searchFilter(params)
	if err != nil {
		return nil, err
	}

	url, err := c.getURL(params.ObjectName)
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("$select", strings.Join(params.Fields.List(), ","))
	url.WithQueryParam("$filter", filter)

	return url, nil
}

// searchFilter returns the `$filter` expression: the raw filter as given, or one built from the field filters.
func searchFilter(params *common.SearchParams) (string, error) {
	if params.RawFilter != nil {
		filter, err := common.RawFilterAs[ODataFilter](*params.RawFilter)
		if err != nil {
			return "", err
		}

		return filter.Expression, nil
	}

	conditions := make([]string, 0, len(params.Filter.FieldFilters))

	for _, filter := range params.Filter.FieldFilters {
		if filter.Operator != common.FilterOperatorEQ {
			return "", fmt.Errorf("%w: %q", common.ErrSearchFilterOperatorUnsupported, filter.Operator)
		}

		condition, err := equalityCondition(filter.FieldName, filter.Value)
		if err != nil {
			return "", err
		}

		conditions = append(conditions, condition)
	}

	return strings.Join(conditions, " and "), nil
}

// equalityCondition returns an `eq` comparison of the field with the value as an OData literal.
//
// Strings are quoted, a quote inside is escaped by doubling it.
// GUIDs are given as strings: the Web API matches identifier and lookup fields against quoted GUIDs.
// Numbers and booleans are not quoted. Times are written in UTC.
//
// https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/query/filter-rows#comparison-operators
func equalityCondition(fieldName string, value any) (string, error) {
	var literal string

	switch data := value.(type) {
	case string:
		literal = "'" + strings.ReplaceAll(data, "'", "''") + "'"
	case bool:
		literal = strconv.FormatBool(data)
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		literal = fmt.Sprint(data)
	case float32:
		// Avoids exponent notation (e.g. 1.5e+07).
		literal = strconv.FormatFloat(float64(data), 'f', -1, 32)
	case float64:
		// Avoids exponent notation (e.g. 1.5e+07).
		literal = strconv.FormatFloat(data, 'f', -1, 64)
	case time.Time:
		literal = datautils.Time.FormatRFC3339inUTC(data)
	default:
		return "", fmt.Errorf("%w: unsupported equality value type %T",
			common.ErrSearchFilterValueUnsupported, value)
	}

	return fieldName + " eq " + literal, nil
}
