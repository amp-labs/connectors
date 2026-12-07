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

var (
	errUnsupportedSearchOperator = errors.New("unsupported search operator")
	errFieldNotFilterable        = errors.New("field cannot be filtered")
)

// filterableFields lists, per object, the fields Chargebee filters with `[is]`.
// Chargebee silently ignores a filter on any other field and returns every record,
// so other fields are rejected here instead. Timestamps are left out: Chargebee
// rejects `[is]` on them. Checked against a live site.
// https://apidocs.chargebee.com/docs/api/customers#list_customers
// https://apidocs.chargebee.com/docs/api/invoices#list_invoices
// https://apidocs.chargebee.com/docs/api/subscriptions#list_subscriptions
//
//nolint:gochecknoglobals
var filterableFields = map[string]datautils.StringSet{
	"customers": datautils.NewStringSet(
		"id", "first_name", "last_name", "email", "company", "phone", "auto_collection", "taxability",
		"auto_close_invoices", "channel", "offline_payment_method", "business_entity_id",
	),
	"invoices": datautils.NewStringSet(
		"id", "subscription_id", "customer_id", "recurring", "status", "price_type", "total", "amount_paid",
		"amount_adjusted", "credits_applied", "amount_due", "dunning_status", "payment_owner", "void_reason_code",
		"channel",
	),
	"subscriptions": datautils.NewStringSet(
		"id", "customer_id", "item_id", "item_price_id", "plan_id", "status", "cancel_reason",
		"cancel_reason_code", "remaining_billing_cycles", "has_scheduled_changes", "decommissioned",
		"offline_payment_method", "override_relationship", "auto_close_invoices", "channel", "business_entity_id",
	),
}

// Search lists customers, invoices or subscriptions with equality filters.
// Each filter becomes Chargebee's `<field>[is]=<value>` list filter, using the
// field names Read returns; Chargebee AND-joins them.
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: not supported by Chargebee", common.ErrInvalidRawFilter)
	}

	fields, ok := filterableFields[params.ObjectName]
	if !ok {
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

		if !fields.Has(filter.FieldName) {
			return nil, fmt.Errorf("%w: %s on %s", errFieldNotFilterable, filter.FieldName, params.ObjectName)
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
