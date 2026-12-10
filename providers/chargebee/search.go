package chargebee

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
)

var (
	errUnsupportedSearchOperator = errors.New("unsupported search operator")
	errFieldNotFilterable        = errors.New("field cannot be filtered")
	errRepeatedFilterField       = errors.New("field is filtered more than once")
	errUnsupportedFilterValue    = errors.New("unsupported filter value")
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

	allowedFields, ok := filterableFields[params.ObjectName]
	if !ok {
		return nil, common.ErrOperationNotSupportedForObject
	}

	url, err := c.buildSearchURL(params, allowedFields)
	if err != nil {
		return nil, err
	}

	resp, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	return parseRecords(resp, params.ObjectName, params.Fields, url)
}

func (c *Connector) buildSearchURL(
	params *common.SearchParams, allowedFields datautils.StringSet,
) (*urlbuilder.URL, error) {
	// The next page URL already carries the filters, page size and offset.
	if params.NextPage != "" {
		return urlbuilder.New(params.NextPage.String())
	}

	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, apiVersion, params.ObjectName)
	if err != nil {
		return nil, err
	}

	if err := addSearchFilters(url, allowedFields, params); err != nil {
		return nil, err
	}

	limit := readhelper.PageSizeUpTo(common.ReadParams{PageSize: int(params.Limit)}, pageSize)
	url.WithQueryParam("limit", strconv.Itoa(limit))

	return url, nil
}

// addSearchFilters adds one `<field>[is]` param per filter. Chargebee field names are
// lowercase, matched case-insensitively like Read's fields. A query param holds one
// value, so a field filtered twice is rejected rather than keeping only the last value.
func addSearchFilters(url *urlbuilder.URL, allowedFields datautils.StringSet, params *common.SearchParams) error {
	seen := datautils.NewStringSet()

	for _, filter := range params.Filter.FieldFilters {
		if filter.Operator != common.FilterOperatorEQ {
			return fmt.Errorf("%w: %q", errUnsupportedSearchOperator, filter.Operator)
		}

		field := strings.ToLower(filter.FieldName)
		if !allowedFields.Has(field) {
			return fmt.Errorf("%w: %s on %s", errFieldNotFilterable, filter.FieldName, params.ObjectName)
		}

		if seen.Has(field) {
			return fmt.Errorf("%w: %s", errRepeatedFilterField, filter.FieldName)
		}

		seen.AddOne(field)

		value, err := filterValue(filter.Value)
		if err != nil {
			return fmt.Errorf("%w: %s", err, filter.FieldName)
		}

		url.WithQueryParam(field+"[is]", value)
	}

	return nil
}

// filterValue renders a scalar filter value as a query param value. JSON numbers
// arrive as float64, which fmt would print in exponent form (1.7e+09) for large amounts.
func filterValue(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case bool:
		return strconv.FormatBool(v), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case int, int32, int64:
		return fmt.Sprint(v), nil
	default:
		return "", fmt.Errorf("%w %T", errUnsupportedFilterValue, value)
	}
}
