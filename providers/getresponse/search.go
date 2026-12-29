package getresponse

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

const (
	searchFieldContactID  = "contactId"
	searchFieldID         = "id"
	searchFieldEmail      = "email"
	searchFieldCampaignID = "campaignId"

	exactMatchFlag = "exactMatch"
)

var (
	errUnsupportedSearchOperator = errors.New("unsupported search operator")
	errUnsupportedSearchField    = errors.New("field is not supported in search filter")
	errInvalidSearchFilterValue  = errors.New("invalid search filter value")
	errMultipleSearchFilters     = errors.New("only one search filter is supported")
)

// Search looks up contacts by contact ID, email, or campaign (list) ID.
//
// Supported search criteria (eq only; exactly one filter):
//
//   - contactId or id — GET /v3/contacts/{contactId}; missing contact returns an empty result.
//   - email — GET /v3/contacts with query[email] and additionalFlags=exactMatch.
//   - campaignId — GET /v3/contacts with query[campaignId] (all contacts on that list/campaign).
//
// List lookups use the same pagination as Read (page / perPage). NextPage continues a list search.
//
// https://apireference.getresponse.com/#operation/getContact
// https://apireference.getresponse.com/#operation/getContactList
func (c *Connector) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if params.ObjectName != objectContacts {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if params.RawFilter != nil {
		return nil, fmt.Errorf("%w: raw filters are not supported", common.ErrInvalidRawFilter)
	}

	if params.NextPage != "" {
		return c.searchContactList(ctx, params, params.NextPage.String())
	}

	field, value, err := resolveContactSearchFilter(params)
	if err != nil {
		return nil, err
	}

	switch field {
	case searchFieldContactID, searchFieldID:
		return c.searchContactByID(ctx, params, value)
	case searchFieldEmail, searchFieldCampaignID:
		listURL, buildErr := c.buildContactListSearchURL(params, field, value)
		if buildErr != nil {
			return nil, buildErr
		}

		return c.searchContactList(ctx, params, listURL.String())
	default:
		return nil, fmt.Errorf("%w: %q", errUnsupportedSearchField, field)
	}
}

func resolveContactSearchFilter(params *common.SearchParams) (field, value string, err error) {
	filters := params.Filter.FieldFilters
	if len(filters) != 1 {
		if len(filters) == 0 {
			return "", "", common.ErrMissingSearchFilters
		}

		return "", "", errMultipleSearchFilters
	}

	filter := filters[0]
	if filter.Operator != common.FilterOperatorEQ {
		return "", "", fmt.Errorf("%w: %q", errUnsupportedSearchOperator, filter.Operator)
	}

	fieldName := strings.TrimSpace(filter.FieldName)

	switch strings.ToLower(fieldName) {
	case searchFieldID:
		field = searchFieldID
	case strings.ToLower(searchFieldContactID):
		field = searchFieldContactID
	case searchFieldEmail:
		field = searchFieldEmail
	case strings.ToLower(searchFieldCampaignID):
		field = searchFieldCampaignID
	default:
		return "", "", fmt.Errorf("%w: %q", errUnsupportedSearchField, filter.FieldName)
	}

	value, err = contactSearchFilterValue(filter.Value)
	if err != nil {
		return "", "", fmt.Errorf("%w: %s", err, field)
	}

	return field, value, nil
}

func contactSearchFilterValue(value any) (string, error) {
	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return "", errInvalidSearchFilterValue
		}

		return v, nil
	case float64:
		return strconv.FormatInt(int64(v), 10), nil
	case int, int64:
		return fmt.Sprint(v), nil
	default:
		return "", fmt.Errorf("%w: %T", errInvalidSearchFilterValue, value)
	}
}

func (c *Connector) searchContactByID(
	ctx context.Context, params *common.SearchParams, contactID string,
) (*common.SearchResult, error) {
	contactURL, err := urlbuilder.New(c.ProviderInfo().BaseURL, apiVersion, "contacts", contactID)
	if err != nil {
		return nil, err
	}

	c.applyContactFieldsQuery(contactURL, params)

	empty := &common.SearchResult{
		Rows: 0,
		Data: []common.ReadResultRow{},
		Done: true,
	}

	resp, err := c.JSONHTTPClient().Get(ctx, contactURL.String())
	if err != nil {
		if isContactSearchNotFound(err) {
			return empty, nil
		}

		return nil, err
	}

	if resp.Code == http.StatusNotFound {
		return empty, nil
	}

	return parseContactSearchResponse(resp, params, nil)
}

func (c *Connector) buildContactListSearchURL(
	params *common.SearchParams, field, value string,
) (*urlbuilder.URL, error) {
	contactURL, err := urlbuilder.New(c.ProviderInfo().BaseURL, apiVersion, "contacts")
	if err != nil {
		return nil, err
	}

	switch field {
	case searchFieldEmail:
		contactURL.WithQueryParam("query[email]", value)
		contactURL.WithQueryParam("additionalFlags", exactMatchFlag)
	case searchFieldCampaignID:
		contactURL.WithQueryParam("query[campaignId]", value)
	}

	c.applyContactSearchPagination(contactURL, params)
	c.applyContactFieldsQuery(contactURL, params)

	return contactURL, nil
}

func (c *Connector) applyContactSearchPagination(contactURL *urlbuilder.URL, params *common.SearchParams) {
	pageSizeParam := pageSize
	if params.Limit > 0 {
		pageSizeParam = strconv.FormatInt(params.Limit, 10)
		if int(params.Limit) > maxPageSizeInt {
			pageSizeParam = strconv.Itoa(maxPageSizeInt)
		}
	} else {
		pageSizeParam = readhelper.PageSizeWithDefaultStr(
			common.ReadParams{PageSize: 0},
			strconv.Itoa(maxPageSizeInt),
		)
	}

	contactURL.WithQueryParam(pageSizeKey, pageSizeParam)
	contactURL.WithQueryParam(pageKey, "1")
}

func (c *Connector) applyContactFieldsQuery(contactURL *urlbuilder.URL, params *common.SearchParams) {
	fieldNames := contactReadFieldsQueryForAPI(params.Fields.List())
	if len(fieldNames) == 0 {
		return
	}

	contactURL.WithQueryParam("fields", strings.Join(fieldNames, ","))
}

func (c *Connector) searchContactList(
	ctx context.Context, params *common.SearchParams, rawURL string,
) (*common.SearchResult, error) {
	resp, err := c.JSONHTTPClient().Get(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	requestURL, parseErr := url.Parse(rawURL)
	if parseErr != nil {
		return nil, parseErr
	}

	return parseContactSearchResponse(resp, params, requestURL)
}

func parseContactSearchResponse(
	resp *common.JSONHTTPResponse, params *common.SearchParams, requestURL *url.URL,
) (*common.SearchResult, error) {
	var nextPage common.NextPageFunc
	if requestURL != nil {
		nextPage = makeNextRecordsURL(requestURL)
	} else {
		nextPage = func(*ajson.Node) (string, error) { return "", nil }
	}

	marshal := readhelper.MakeMarshaledDataFuncWithId(
		contactReadRecordCustomFieldsTransformer,
		readhelper.NewIdField("contactId"),
	)

	readResult, err := common.ParseResult(
		resp,
		contactSearchRecords,
		nextPage,
		marshal,
		params.Fields,
	)
	if err != nil {
		return nil, err
	}

	return &common.SearchResult{
		Rows:     readResult.Rows,
		Data:     readResult.Data,
		NextPage: readResult.NextPage,
		Done:     readResult.Done,
	}, nil
}

// contactSearchRecords accepts a contact list (array) or a single contact object from GET by ID.
func contactSearchRecords(node *ajson.Node) ([]*ajson.Node, error) {
	if node == nil || node.IsNull() {
		return nil, nil
	}

	if node.IsArray() {
		return jsonquery.New(node).ArrayOptional("")
	}

	return []*ajson.Node{node}, nil
}

func isContactSearchNotFound(err error) bool {
	if errors.Is(err, common.ErrNotFound) {
		return true
	}

	var httpErr *common.HTTPError
	if errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound {
		return true
	}

	return false
}
