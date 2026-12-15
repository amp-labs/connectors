package zoho

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/logging"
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
	errSearchValueNotString       = errors.New("search value must be a string")
	errSearchValueNotSupported    = errors.New("search value contains characters that change Zoho's matching")
)

// deskSearchReservedTokens change what a Zoho Desk search value means: a comma
// makes the value an OR of its parts, `*` is a wildcard, and `${...}` is a
// placeholder such as ${empty} or ${notEmpty}. An equality filter must not
// smuggle any of them in, so values containing them are refused.
//
//nolint:gochecknoglobals
var deskSearchReservedTokens = []string{",", "*", "${"}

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
//
// FilterOperatorEQ is Zoho's own matching, not strict equality. Zoho matches whole
// words, so lastName "Smith" also returns "Smith Jones", and email "jane" returns
// jane@ at every domain. Phone numbers match regardless of formatting. Values must be
// strings without `,`, `*` or `${`, which would turn the search into an OR, a wildcard
// or an empty check. Zoho needs at least three characters per value.
//
// Zoho returns at most 5,000 records per search (start index 0-4999). A search with
// more matches ends after the 5,000th record with Done set; a warning is logged.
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
		getNextRecordsURLDeskSearch(ctx, params.ObjectName, url),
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

		value, err := deskSearchValue(filter)
		if err != nil {
			return nil, err
		}

		url.WithQueryParam(filter.FieldName, value)
	}

	url.WithQueryParam("from", "0")
	url.WithQueryParam("limit", strconv.Itoa(deskSearchLimit(params.Limit)))

	return url, nil
}

// deskSearchValue accepts only string values. Zoho ids are 19 digits, more than a
// JSON number keeps exactly, and other types have no single text form Zoho expects.
func deskSearchValue(filter common.FieldFilter) (string, error) {
	value, ok := filter.Value.(string)
	if !ok {
		return "", fmt.Errorf("%w: %s is %T", errSearchValueNotString, filter.FieldName, filter.Value)
	}

	for _, token := range deskSearchReservedTokens {
		if strings.Contains(value, token) {
			return "", fmt.Errorf("%w: %s contains %q", errSearchValueNotSupported, filter.FieldName, token)
		}
	}

	return value, nil
}

func deskSearchLimit(limit int64) int {
	if limit <= 0 || limit > deskSearchMaxLimit {
		return deskSearchMaxLimit
	}

	return int(limit)
}

// getNextRecordsURLDeskSearch pages by index: a full page means there may be more,
// and the next page starts `limit` records later. Zoho rejects a start past 4999,
// so a full page that reaches that cap ends the search and logs that it was cut off.
func getNextRecordsURLDeskSearch(ctx context.Context, objectName string, url *urlbuilder.URL) common.NextPageFunc {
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
		if len(records) < limit {
			return "", nil
		}

		if next > deskSearchMaxFrom {
			logging.Logger(ctx).Warn("Zoho Desk search stopped at its 5,000 record cap; more records may match",
				"object", objectName, "returned", next)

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
