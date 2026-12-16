package dynamicscrm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/google/uuid"
)

const (
	objectNameContacts  = "contacts"
	objectNameIncidents = "incidents"

	// Filter field names, as named by the Web API.
	searchFieldContactID        = "contactid"
	searchFieldEmail            = "emailaddress1"
	searchFieldPhone            = "telephone1"
	searchFieldMobilePhone      = "mobilephone"
	searchFieldIncidentID       = "incidentid"
	searchFieldCaseNumber       = "ticketnumber"
	searchFieldCustomerID       = "_customerid_value"
	searchFieldPrimaryContactID = "_primarycontactid_value"
)

var (
	// ErrUnsupportedSearchField is returned when a filter names a field the object cannot be looked up by.
	ErrUnsupportedSearchField = errors.New("field is not supported in search filter")

	// ErrUnsupportedSearchOperator is returned for any operator other than equality.
	ErrUnsupportedSearchOperator = errors.New("unsupported search operator")

	// ErrUnsupportedSearchFilterCombination is returned when more than one field filter is given.
	ErrUnsupportedSearchFilterCombination = errors.New("unsupported combination of search filters")

	// ErrInvalidSearchValue is returned when a filter value is not a string, is empty,
	// or is not a GUID where an identifier is expected.
	ErrInvalidSearchValue = errors.New("invalid search filter value")
)

// searchableFields lists the fields each object can be looked up by.
var searchableFields = datautils.Map[string, datautils.StringSet]{ // nolint:gochecknoglobals
	objectNameContacts: datautils.NewStringSet(
		searchFieldContactID, searchFieldEmail, searchFieldPhone, searchFieldMobilePhone,
	),
	objectNameIncidents: datautils.NewStringSet(
		searchFieldIncidentID, searchFieldCaseNumber, searchFieldCustomerID, searchFieldPrimaryContactID,
	),
}

// searchIDFields names the primary key of each searchable object, which becomes the identifier of a row.
var searchIDFields = datautils.Map[string, string]{ // nolint:gochecknoglobals
	objectNameContacts:  searchFieldContactID,
	objectNameIncidents: searchFieldIncidentID,
}

// identifierSearchFields holds the fields whose values are GUIDs.
var identifierSearchFields = datautils.NewStringSet( // nolint:gochecknoglobals
	searchFieldContactID, searchFieldIncidentID, searchFieldCustomerID, searchFieldPrimaryContactID,
)

// Search looks up records by an exact value of one of their fields. A search is always by a single field.
//
// Contacts can be found by `contactid`, `emailaddress1`, `telephone1` and `mobilephone`.
// Cases (`incidents`) by `incidentid`, `ticketnumber` (the case number),
// `_customerid_value` (the customer, a contact or an account) and `_primarycontactid_value`.
//
// Every lookup is a `$filter` equality on the entity set, so a value that matches nothing produces an empty result.
// Identifiers must be GUIDs. Emails match case-insensitively.
// Phones match the stored value exactly, formatting is not normalized:
// a number stored as `614-555-0123` is not found by `6145550123`.
//
// https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/query/filter-rows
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

	searchURL, err := c.buildSearchURL(params)
	if err != nil {
		return nil, err
	}

	pageSize := readhelper.PageSizeUpTo(common.ReadParams{PageSize: int(params.Limit)}, DefaultPageSize)

	rsp, err := c.Client.Get(ctx, searchURL.String(), newPaginationHeader(pageSize), common.Header{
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
		readhelper.MakeGetMarshaledDataWithId(readhelper.NewIdField(searchIDFields[params.ObjectName])),
		params.Fields,
	)
}

// buildSearchURL returns the URL of the next page, or of the first page of records matching the filter.
func (c *Connector) buildSearchURL(params *common.SearchParams) (*urlbuilder.URL, error) {
	if len(params.NextPage) != 0 {
		return constructURL(params.NextPage.String())
	}

	filter, err := resolveSearchFilter(params)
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

// resolveSearchFilter validates the filter and returns it as an OData `$filter` expression.
func resolveSearchFilter(params *common.SearchParams) (string, error) {
	supported := searchableFields[params.ObjectName]

	if len(params.Filter.FieldFilters) != 1 {
		return "", fmt.Errorf("%w: exactly one field filter is expected, got %d",
			ErrUnsupportedSearchFilterCombination, len(params.Filter.FieldFilters))
	}

	filter := params.Filter.FieldFilters[0]

	if filter.Operator != common.FilterOperatorEQ {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedSearchOperator, filter.Operator)
	}

	if !supported.Has(filter.FieldName) {
		return "", fmt.Errorf("%w: %q on %q", ErrUnsupportedSearchField, filter.FieldName, params.ObjectName)
	}

	value, err := common.AssertType[string](filter.Value)
	if err != nil {
		return "", fmt.Errorf("%w: field %q: %w", ErrInvalidSearchValue, filter.FieldName, err)
	}

	value = strings.TrimSpace(value)

	if value == "" {
		return "", fmt.Errorf("%w: field %q is empty", ErrInvalidSearchValue, filter.FieldName)
	}

	if identifierSearchFields.Has(filter.FieldName) {
		id, err := uuid.Parse(value)
		if err != nil {
			return "", fmt.Errorf("%w: field %q expects a GUID, got %q",
				ErrInvalidSearchValue, filter.FieldName, value)
		}

		// GUIDs are OData literals of their own and are not quoted.
		return filter.FieldName + " eq " + id.String(), nil
	}

	// String literals are quoted, a quote inside is escaped by doubling it.
	return filter.FieldName + " eq '" + strings.ReplaceAll(value, "'", "''") + "'", nil
}
