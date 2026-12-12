package zendesksupport

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

const (
	objectNameUsers = "users"

	// Filter field names.
	searchFieldID          = "id"
	searchFieldEmail       = "email"
	searchFieldPhone       = "phone"
	searchFieldRequesterID = "requester_id"

	// maxSearchPageSize is the largest page size accepted by both
	// the user search (offset pagination) and the requested tickets list (cursor pagination).
	maxSearchPageSize = 100
)

var (
	// ErrUnsupportedSearchField is returned when a filter names a field the object cannot be looked up by.
	ErrUnsupportedSearchField = errors.New("field is not supported in search filter")

	// ErrUnsupportedSearchOperator is returned for any operator other than equality.
	ErrUnsupportedSearchOperator = errors.New("unsupported search operator")

	// ErrUnsupportedSearchFilterCombination is returned when more than one field filter is given.
	ErrUnsupportedSearchFilterCombination = errors.New("unsupported combination of search filters")

	// ErrInvalidSearchValue is returned when a filter value is not a string, is empty,
	// is a non-numeric identifier, or contains a quote.
	ErrInvalidSearchValue = errors.New("invalid search filter value")
)

// searchableFields lists the fields each object can be looked up by.
var searchableFields = datautils.Map[string, datautils.StringSet]{ // nolint:gochecknoglobals
	objectNameUsers:   datautils.NewStringSet(searchFieldID, searchFieldEmail, searchFieldPhone),
	objectNameTickets: datautils.NewStringSet(searchFieldID, searchFieldRequesterID),
}

// identifierSearchFields holds the fields with numeric Zendesk identifiers.
var identifierSearchFields = datautils.NewStringSet(searchFieldID, searchFieldRequesterID) // nolint:gochecknoglobals

// singleRecordResponseKeys is where the record is located in the "show" endpoint response.
var singleRecordResponseKeys = datautils.Map[string, string]{ // nolint:gochecknoglobals
	objectNameUsers:   "user",
	objectNameTickets: "ticket",
}

// Search looks up records by an exact value of one of their fields. A search is always by a single field.
//
// Users can be found by `id`, `email` and `phone`. Tickets by `id` and `requester_id`.
//
// Lookups by `id` are served by the "show" endpoints. A record that does not exist produces an empty result.
// Users are looked up by `email` and `phone` via the user search, with the query scoped to that
// single property and the value quoted. It is backed by the search index, so a newly created user may take
// a few minutes to show up. Both match the whole value: a part of an email or a phone number finds nothing.
// Emails match case-insensitively. Phones match by their digits, so a number stored as `+15555550100`
// is also found by `15555550100` and `+1 (555) 555-0100`, but not by `5555550100`.
// Tickets of a requester are served by the "requested tickets" list, which is not index backed.
//
// Ticket records carry custom fields under their human-readable names, the same as Read produces.
//
// https://developer.zendesk.com/api-reference/ticketing/users/users/#show-user
// https://developer.zendesk.com/api-reference/ticketing/users/users/#search-users
// https://developer.zendesk.com/api-reference/ticketing/tickets/tickets/#show-ticket
// https://developer.zendesk.com/api-reference/ticketing/tickets/tickets/#list-tickets
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: raw filters are not supported", common.ErrInvalidRawFilter)
	}

	if !searchableFields.Has(params.ObjectName) {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if params.NextPage != "" {
		// Only the list endpoints are paginated.
		return c.searchList(ctx, params, params.NextPage.String())
	}

	field, value, err := resolveSearchFilter(params)
	if err != nil {
		return nil, err
	}

	if field == searchFieldID {
		return c.searchSingleRecord(ctx, params, value)
	}

	listURL, err := c.buildSearchListURL(params, field, value)
	if err != nil {
		return nil, err
	}

	return c.searchList(ctx, params, listURL.String())
}

// searchList queries an endpoint which responds with a page of records.
// The response key of every such endpoint matches the one of the Read.
func (c *Connector) searchList(
	ctx context.Context, params *common.SearchParams, rawURL string,
) (*common.SearchResult, error) {
	resp, err := c.Client.Get(ctx, rawURL)
	if err != nil {
		// Tickets of a requester who does not exist.
		if errors.Is(err, common.ErrNotFound) {
			return &common.SearchResult{
				Rows: 0,
				Data: []common.ReadResultRow{},
				Done: true,
			}, nil
		}

		return nil, err
	}

	customFields, err := c.requestCustomTicketFields(ctx, params.ObjectName)
	if err != nil {
		return nil, err
	}

	return common.ParseResult(
		resp,
		getRecords(params.ObjectName),
		getNextRecordsURL,
		common.MakeMarshaledDataFunc(c.attachReadCustomFields(customFields)),
		params.Fields,
	)
}

// searchSingleRecord fetches one record by its identifier.
// Missing record is not an error, the result is then empty.
func (c *Connector) searchSingleRecord(
	ctx context.Context, params *common.SearchParams, identifier string,
) (*common.SearchResult, error) {
	recordURL, err := urlbuilder.New(c.BaseURL, apiVersion, params.ObjectName, identifier)
	if err != nil {
		return nil, err
	}

	result := &common.SearchResult{
		Rows: 0,
		Data: []common.ReadResultRow{},
		Done: true,
	}

	resp, err := c.Client.Get(ctx, recordURL.String())
	if err != nil {
		if errors.Is(err, common.ErrNotFound) {
			return result, nil
		}

		return nil, err
	}

	body, ok := resp.Body()
	if !ok {
		return result, nil
	}

	record, err := jsonquery.New(body).ObjectRequired(singleRecordResponseKeys[params.ObjectName])
	if err != nil {
		return nil, err
	}

	customFields, err := c.requestCustomTicketFields(ctx, params.ObjectName)
	if err != nil {
		return nil, err
	}

	result.Data, err = common.MakeMarshaledDataFunc(c.attachReadCustomFields(customFields))(
		[]*ajson.Node{record}, params.Fields.List(),
	)
	if err != nil {
		return nil, err
	}

	result.Rows = int64(len(result.Data))

	return result, nil
}

// buildSearchListURL returns the first page URL of a lookup served by a list endpoint.
func (c *Connector) buildSearchListURL(
	params *common.SearchParams, field, value string,
) (*urlbuilder.URL, error) {
	limit := int64(maxSearchPageSize)
	if params.Limit > 0 && params.Limit < maxSearchPageSize {
		limit = params.Limit
	}

	pageSize := strconv.FormatInt(limit, 10)

	if field == searchFieldRequesterID {
		// https://developer.zendesk.com/api-reference/ticketing/tickets/tickets/#list-tickets
		listURL, err := urlbuilder.New(c.BaseURL, apiVersion, objectNameUsers, value, "tickets", "requested")
		if err != nil {
			return nil, err
		}

		listURL.WithQueryParam("page[size]", pageSize)

		return listURL, nil
	}

	// https://developer.zendesk.com/api-reference/ticketing/users/users/#search-users
	listURL, err := urlbuilder.New(c.BaseURL, apiVersion, objectNameUsers, "search")
	if err != nil {
		return nil, err
	}

	// Quoting keeps a value containing spaces, such as a formatted phone number, a single term.
	listURL.WithQueryParam("query", field+`:"`+value+`"`)
	listURL.WithQueryParam("per_page", pageSize)

	return listURL, nil
}

// resolveSearchFilter validates the filter and returns the field to look up by and the value to look for.
func resolveSearchFilter(params *common.SearchParams) (field, value string, err error) {
	supported := searchableFields[params.ObjectName]

	if len(params.Filter.FieldFilters) != 1 {
		return "", "", fmt.Errorf("%w: exactly one field filter is expected, got %d",
			ErrUnsupportedSearchFilterCombination, len(params.Filter.FieldFilters))
	}

	filter := params.Filter.FieldFilters[0]

	if filter.Operator != common.FilterOperatorEQ {
		return "", "", fmt.Errorf("%w: %q", ErrUnsupportedSearchOperator, filter.Operator)
	}

	if !supported.Has(filter.FieldName) {
		return "", "", fmt.Errorf("%w: %q on %q", ErrUnsupportedSearchField, filter.FieldName, params.ObjectName)
	}

	value, err = common.AssertType[string](filter.Value)
	if err != nil {
		return "", "", fmt.Errorf("%w: field %q: %w", ErrInvalidSearchValue, filter.FieldName, err)
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return "", "", fmt.Errorf("%w: field %q is empty", ErrInvalidSearchValue, filter.FieldName)
	}

	if identifierSearchFields.Has(filter.FieldName) {
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return "", "", fmt.Errorf("%w: field %q expects a numeric identifier, got %q",
				ErrInvalidSearchValue, filter.FieldName, value)
		}

		return filter.FieldName, value, nil
	}

	// A quote would end the quoted value and turn the rest into a search query of its own.
	if strings.Contains(value, `"`) {
		return "", "", fmt.Errorf("%w: field %q cannot contain quotes", ErrInvalidSearchValue, filter.FieldName)
	}

	return filter.FieldName, value, nil
}
