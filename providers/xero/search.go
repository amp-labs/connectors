package xero

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
)

var (
	errUnsupportedSearchOperator = errors.New("unsupported search operator")
	errRepeatedFilterField       = errors.New("field is filtered more than once")
)

// searchQueryParams maps a lowercased field name onto the Xero query parameter
// that filters on it directly. Xero recommends these over `where`: they are
// indexed and accept GUIDs without the guid("...") wrapper `where` needs.
// Any other field is filtered with a `where` clause.
// https://developer.xero.com/documentation/api/accounting/contacts#optimised-use-of-the-where-filter
// https://developer.xero.com/documentation/api/accounting/invoices#get-invoices
//
//nolint:gochecknoglobals
var searchQueryParams = map[string]map[string]string{
	"contacts": {
		"contactid": "IDs",
	},
	"invoices": {
		"invoiceid":         "IDs",
		"invoicenumber":     "InvoiceNumbers",
		"contact.contactid": "ContactIDs",
		"status":            "Statuses",
	},
}

// Search lists contacts or invoices with equality filters. Fields Xero has a
// dedicated query parameter for use it; the rest are AND-joined into `where`.
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: not supported by Xero", common.ErrInvalidRawFilter)
	}

	queryParams, ok := searchQueryParams[params.ObjectName]
	if !ok {
		return nil, common.ErrOperationNotSupportedForObject
	}

	url, err := c.constructURL(params.ObjectName)
	if err != nil {
		return nil, err
	}

	if err := addSearchFilters(url, queryParams, params.Filter.FieldFilters); err != nil {
		return nil, err
	}

	readParams := common.ReadParams{
		ObjectName: params.ObjectName,
		Fields:     params.Fields,
		NextPage:   params.NextPage,
		PageSize:   int(params.Limit),
	}

	addPagination(url, readParams)

	resp, err := c.JSONHTTPClient().Get(ctx, url.String(),
		common.Header{Key: "Xero-Tenant-Id", Value: c.tenantId},
		common.Header{Key: "Accept", Value: "application/json"},
	)
	if err != nil {
		return nil, err
	}

	return c.parseReadResponse(ctx, readParams, nil, resp)
}

// addSearchFilters adds the filters to the URL. A dedicated query param holds one value,
// so a field filtered twice through one is rejected rather than keeping only the last value.
// Repeats in `where` need no check: they are AND-joined like any other field.
func addSearchFilters(url *urlbuilder.URL, queryParams map[string]string, filters []common.FieldFilter) error {
	var where []string

	for _, filter := range filters {
		if filter.Operator != common.FilterOperatorEQ {
			return fmt.Errorf("%w: %q", errUnsupportedSearchOperator, filter.Operator)
		}

		if param, ok := queryParams[strings.ToLower(filter.FieldName)]; ok {
			if _, set := url.GetFirstQueryParam(param); set {
				return fmt.Errorf("%w: %s", errRepeatedFilterField, filter.FieldName)
			}

			url.WithQueryParam(param, fmt.Sprint(filter.Value))
		} else {
			where = append(where, filter.FieldName+"=="+whereValue(filter.Value))
		}
	}

	if len(where) != 0 {
		url.WithQueryParam("where", strings.Join(where, " AND "))
	}

	return nil
}

// whereValue renders a filter value as a `where` literal: strings are quoted, bools and numbers are not.
func whereValue(value any) string {
	switch v := value.(type) {
	case string:
		return strconv.Quote(v)
	default:
		return fmt.Sprint(v)
	}
}
