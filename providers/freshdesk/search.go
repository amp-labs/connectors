package freshdesk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
)

const (
	objectNameContacts = "contacts"
	objectNameTickets  = "tickets"

	// Filter field names.
	searchFieldID          = "id"
	searchFieldEmail       = "email"
	searchFieldPhone       = "phone"
	searchFieldMobile      = "mobile"
	searchFieldRequesterID = "requester_id"

	// maxSearchPageSize is the largest page size accepted by the contacts and tickets lists.
	maxSearchPageSize = 100

	// ticketsUpdatedSinceAll widens the tickets list, which otherwise returns only tickets created in the last 30 days.
	ticketsUpdatedSinceAll = "1970-01-01T00:00:00Z"
)

var (
	// ErrUnsupportedSearchField is returned when a filter names a field the object cannot be looked up by.
	ErrUnsupportedSearchField = errors.New("field is not supported in search filter")

	// ErrUnsupportedSearchOperator is returned for any operator other than equality.
	ErrUnsupportedSearchOperator = errors.New("unsupported search operator")

	// ErrUnsupportedSearchFilterCombination is returned when more than one field filter is given.
	ErrUnsupportedSearchFilterCombination = errors.New("unsupported combination of search filters")

	// ErrInvalidSearchValue is returned when a filter value is not a string, is empty,
	// or is an identifier that is not a whole non-negative number.
	ErrInvalidSearchValue = errors.New("invalid search filter value")
)

// searchableFields lists the fields each object can be looked up by.
var searchableFields = datautils.Map[string, datautils.StringSet]{ // nolint:gochecknoglobals
	objectNameContacts: datautils.NewStringSet(searchFieldID, searchFieldEmail, searchFieldPhone, searchFieldMobile),
	objectNameTickets:  datautils.NewStringSet(searchFieldID, searchFieldRequesterID),
}

// identifierSearchFields holds the fields with numeric Freshdesk identifiers.
var identifierSearchFields = datautils.NewStringSet(searchFieldID, searchFieldRequesterID) // nolint:gochecknoglobals

// Search looks up records by an exact value of one of their fields. A search is always by a single field.
//
// Contacts can be found by `id`, `email`, `phone` and `mobile`. Tickets by `id` and `requester_id`.
// Identifiers can be given as strings or numbers, other values as strings.
//
// Lookups by `id` are served by the "view" endpoints. A record that does not exist produces an empty result.
// Contacts are looked up by `email`, `phone` and `mobile` via the filters of the contacts list.
// Emails match case-insensitively, and a value that is not an email address is rejected by Freshdesk.
// Phone and mobile match the stored value exactly, formatting is not normalized: a number stored as `+15555550123`
// is not found by `15555550123`, nor `8295701297` by `829-570-1297`. A phone filter does not match the mobile field.
// Tickets of a requester are served by the tickets list filtered by requester,
// widened beyond its default window of the last 30 days. A requester that does not exist produces an empty result.
// Archived tickets are served by a separate endpoint and may not be found by the ticket lookups.
//
// https://developers.freshdesk.com/api/#view_contact
// https://developers.freshdesk.com/api/#list_all_contacts
// https://developers.freshdesk.com/api/#view_a_ticket
// https://developers.freshdesk.com/api/#list_all_tickets
func (conn *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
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
		return conn.searchRecords(ctx, params, params.NextPage.String())
	}

	field, value, err := resolveSearchFilter(params)
	if err != nil {
		return nil, err
	}

	searchURL, err := conn.buildSearchURL(params, field, value)
	if err != nil {
		return nil, err
	}

	return conn.searchRecords(ctx, params, searchURL.String())
}

// searchRecords requests either a single record or a page of records.
// Both shapes are understood by the Read parser, and so is the Link header of the next page.
func (conn *Connector) searchRecords(
	ctx context.Context, params *common.SearchParams, rawURL string,
) (*common.SearchResult, error) {
	resp, err := conn.Client.Get(ctx, rawURL)
	if err != nil {
		if isRecordNotFound(err) {
			return &common.SearchResult{
				Rows: 0,
				Data: []common.ReadResultRow{},
				Done: true,
			}, nil
		}

		return nil, err
	}

	return common.ParseResult(
		resp,
		extractRecords,
		nextRecordsURL(resp),
		common.GetMarshaledData,
		params.Fields,
	)
}

// buildSearchURL returns the URL of the record or of the first page of records matching the filter.
func (conn *Connector) buildSearchURL(
	params *common.SearchParams, field, value string,
) (*urlbuilder.URL, error) {
	if field == searchFieldID {
		// https://developers.freshdesk.com/api/#view_contact
		// https://developers.freshdesk.com/api/#view_a_ticket
		return urlbuilder.New(conn.BaseURL, restAPIPrefix, params.ObjectName, value)
	}

	limit := int64(maxSearchPageSize)
	if params.Limit > 0 && params.Limit < maxSearchPageSize {
		limit = params.Limit
	}

	listURL, err := urlbuilder.New(conn.BaseURL, restAPIPrefix, params.ObjectName)
	if err != nil {
		return nil, err
	}

	listURL.WithQueryParam(field, value)
	listURL.WithQueryParam(pageKey, strconv.FormatInt(limit, 10))

	if params.ObjectName == objectNameTickets {
		listURL.WithQueryParam(sinceFilterKey, ticketsUpdatedSinceAll)
	}

	return listURL, nil
}

// isRecordNotFound reports whether the lookup failed only because the record does not exist.
// The HTTP client maps a 404 to a retryable error rather than common.ErrNotFound, so the status is inspected.
// Tickets of a requester that does not exist are rejected with a validation error on the requester field.
// Ex: `{"errors":[{"field":"requester_id","message":"There is no contact matching the given requester_id",
// "code":"invalid_value"}],"description":"Validation failed"}`.
func isRecordNotFound(err error) bool {
	httpErr, ok := errors.AsType[*common.HTTPError](err)
	if !ok {
		return false
	}

	if httpErr.Status == http.StatusNotFound {
		return true
	}

	if httpErr.Status != http.StatusBadRequest {
		return false
	}

	var body struct {
		Errors []struct {
			Field string `json:"field"`
			Code  string `json:"code"`
		} `json:"errors"`
	}

	if json.Unmarshal(httpErr.Body, &body) != nil {
		return false
	}

	for _, fieldErr := range body.Errors {
		if fieldErr.Field == searchFieldRequesterID && fieldErr.Code == "invalid_value" {
			return true
		}
	}

	return false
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

	value, err = searchValue(filter.FieldName, filter.Value)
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
	}

	return filter.FieldName, value, nil
}

// searchValue returns the filter value as a string.
// Identifiers are numbers in Freshdesk responses, so they can also be given as integers,
// or as float64, which is how JSON numbers are decoded. Other fields must be strings.
func searchValue(fieldName string, value any) (string, error) {
	if identifierSearchFields.Has(fieldName) {
		switch number := value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return fmt.Sprint(number), nil
		case float64:
			return strconv.FormatFloat(number, 'f', -1, 64), nil
		}
	}

	return common.AssertType[string](value)
}
