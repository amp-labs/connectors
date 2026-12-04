package zoho

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers"
	"github.com/spyzhov/ajson"
)

const (
	// deskSearchMaxLimit is the largest page Zoho Desk search accepts (range 1-100, default 10).
	deskSearchMaxLimit = 100
	// deskSearchMaxFrom is the largest starting index Zoho Desk search accepts (range 0-4999).
	// A search can therefore never return more than 5,000 records.
	deskSearchMaxFrom = 4999
)

var (
	errSearchFieldNotSupported    = errors.New("field cannot be searched on this object")
	errSearchOperatorNotSupported = errors.New("unsupported search operator")
)

// deskSearchableFields lists, per object, the query parameters that Zoho Desk's
// GET /api/v1/{object}/search endpoint documents. Field names are Zoho's own.
//
// Matching is Zoho's, not strict equality: "exact match" fields match whole words
// in the value, string fields accept a trailing `*` wildcard, phone fields accept `*`
// anywhere, and a comma in a value means OR. Searching needs at least three characters,
// and newly created records can take a few minutes to become searchable.
//
// ref: https://desk.zoho.com/DeskAPIDocument#Search
//
//nolint:gochecknoglobals
var deskSearchableFields = map[string]datautils.StringSet{
	// https://desk.zoho.com/DeskAPIDocument#Search_SearchContacts
	"contacts": datautils.NewStringSet(
		"id", "email", "phone", "mobile",
		"fullName", "firstName", "lastName", "accountName", "_all",
	),
	// https://desk.zoho.com/DeskAPIDocument#Search_SearchTickets
	"tickets": datautils.NewStringSet(
		"id", "ticketNumber", "contactId", "accountId", "productId", "departmentId", "assigneeId",
		"email", "phone", "subject", "description", "status", "priority", "channel", "category",
		"contactName", "accountName", "productName", "tag", "_all",
	),
}

// Search looks up Zoho Desk contacts or tickets through the module's search endpoints.
// Each equality filter becomes one query parameter; Zoho applies all of them together.
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if c.moduleID != providers.ModuleZohoDesk {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	// The connector does not accept provider-native filters.
	if params.RawFilter != nil {
		return nil, common.ErrInvalidRawFilter
	}

	url, err := c.buildDeskSearchURL(params)
	if err != nil {
		return nil, err
	}

	res, err := c.Client.Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	// Zoho Desk answers 204 No Content when nothing matches.
	if _, hasData := res.Body(); !hasData {
		return &common.SearchResult{
			Rows: 0,
			Data: []common.ReadResultRow{},
			Done: true,
		}, nil
	}

	return common.ParseResult(res,
		common.ExtractRecordsFromPath(dataKey),
		getNextRecordsURLDeskSearch(url),
		common.GetMarshaledData,
		params.Fields,
	)
}

func (c *Connector) buildDeskSearchURL(params *common.SearchParams) (*urlbuilder.URL, error) {
	if len(params.NextPage) > 0 {
		return urlbuilder.New(params.NextPage.String())
	}

	searchable, ok := deskSearchableFields[params.ObjectName]
	if !ok {
		return nil, common.ErrOperationNotSupportedForObject
	}

	url, err := c.getAPIURL(deskAPIVersion, params.ObjectName+"/search")
	if err != nil {
		return nil, err
	}

	for _, filter := range params.Filter.FieldFilters {
		if filter.Operator != common.FilterOperatorEQ {
			return nil, fmt.Errorf("%w: %q", errSearchOperatorNotSupported, filter.Operator)
		}

		if !searchable.Has(filter.FieldName) {
			return nil, fmt.Errorf("%w: %s.%s", errSearchFieldNotSupported, params.ObjectName, filter.FieldName)
		}

		url.WithQueryParam(filter.FieldName, fmt.Sprint(filter.Value))
	}

	url.WithQueryParam("from", "0")
	url.WithQueryParam("limit", strconv.Itoa(deskSearchLimit(params.Limit)))

	return url, nil
}

func deskSearchLimit(limit int64) int {
	if limit <= 0 || limit > deskSearchMaxLimit {
		return deskSearchMaxLimit
	}

	return int(limit)
}

// getNextRecordsURLDeskSearch pages by index: a full page means there may be more,
// and the next page starts `limit` records later. Zoho rejects a start past 4999.
func getNextRecordsURLDeskSearch(url *urlbuilder.URL) common.NextPageFunc {
	return func(node *ajson.Node) (string, error) {
		records, err := jsonquery.New(node).ArrayOptional(dataKey)
		if err != nil {
			return "", err
		}

		limit, err := queryParamInt(url, "limit")
		if err != nil {
			return "", err
		}

		from, err := queryParamInt(url, "from")
		if err != nil {
			return "", err
		}

		next := from + limit
		if len(records) < limit || next > deskSearchMaxFrom {
			return "", nil
		}

		url.WithQueryParam("from", strconv.Itoa(next))

		return url.String(), nil
	}
}

func queryParamInt(url *urlbuilder.URL, key string) (int, error) {
	value, ok := url.GetFirstQueryParam(key)
	if !ok {
		return 0, fmt.Errorf("%w: %s", errMissingParams, key)
	}

	return strconv.Atoi(value)
}
