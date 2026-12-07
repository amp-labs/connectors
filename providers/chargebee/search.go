package chargebee

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
)

var errUnsupportedSearchOperator = errors.New("unsupported search operator")

//nolint:gochecknoglobals
var searchableObjects = datautils.NewSet("customers", "invoices", "subscriptions")

// Search lists customers, invoices or subscriptions with equality filters.
// Each filter becomes Chargebee's `<field>[is]=<value>` list filter, using the
// field names Read returns; Chargebee AND-joins them and rejects fields it cannot filter on.
// https://apidocs.chargebee.com/docs/api/customers#list_customers
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: not supported by Chargebee", common.ErrInvalidRawFilter)
	}

	if !searchableObjects.Has(params.ObjectName) {
		return nil, common.ErrOperationNotSupportedForObject
	}

	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, apiVersion, params.ObjectName)
	if err != nil {
		return nil, err
	}

	for _, filter := range params.Filter.FieldFilters {
		if filter.Operator != common.FilterOperatorEQ {
			return nil, fmt.Errorf("%w: %q", errUnsupportedSearchOperator, filter.Operator)
		}

		url.WithQueryParam(filter.FieldName+"[is]", filterValue(filter.Value))
	}

	readParams := common.ReadParams{
		ObjectName: params.ObjectName,
		Fields:     params.Fields,
		NextPage:   params.NextPage,
		PageSize:   int(params.Limit),
	}

	addPagination(url, readParams)

	resp, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	return c.parseReadResponse(ctx, readParams, nil, resp)
}

// filterValue renders a filter value as a query param value. JSON numbers arrive
// as float64, which fmt would print in exponent form (1.7e+09) for timestamps.
func filterValue(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}

	return fmt.Sprint(value)
}
