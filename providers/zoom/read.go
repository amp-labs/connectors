package zoom

import (
	"context"
	"fmt"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/zoom/internal/associations"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

func (c *Connector) Read(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if !core.SupportedObjectsByRead.Has(params.ObjectName) {
		return nil, common.ErrOperationNotSupportedForObject
	}

	if params.IsFirstPage() {
		return c.readFirstPage(ctx, params)
	}

	return c.readNextPage(ctx, params)
}

func (c *Connector) readFirstPage(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if core.ObjectCategoryAllUsers.Has(params.ObjectName) {
		return c.readForUsers(ctx, params)
	}

	url, err := c.makeReadUrl(ctx, params)
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("page_size", readhelper.PageSizeWithDefaultStr(params, core.DefaultPageSize))
	addTimeFilterParams(params, url)

	response, err := c.Base.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	return c.parseRecords(ctx, url, response, params)
}

func (c *Connector) makeReadUrl(ctx context.Context, params common.ReadParams) (*urlbuilder.URL, error) {
	if params.ObjectName == core.ObjectNameMeetingInstances.Self {
		// This is the only object that doesn't support "/me" URI part.
		userId, err := c.fetchMyselfUserId(ctx)
		if err != nil {
			return nil, err
		}

		return c.GetReadUrlForUser(params.ObjectName, userId)
	}

	return c.GetReadURL(params.ObjectName)
}

func (c *Connector) readNextPage(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if token, ok := readhelper.GetAggregateToken[string](params.NextPage); ok {
		return c.readNextPageForUsers(ctx, params, token)
	}

	// Default read of the next page.
	// It is not an aggregate token but a raw URL.
	url, err := urlbuilder.New(params.NextPage.String())
	if err != nil {
		return nil, err
	}

	response, err := c.Base.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	return c.parseRecords(ctx, url, response, params)
}

func (c *Connector) parseRecords(ctx context.Context,
	url *urlbuilder.URL,
	resp *common.JSONHTTPResponse,
	params common.ReadParams,
) (*common.ReadResult, error) {
	responseFieldName := objectNameToResponseField[params.ObjectName]
	identifier := objectNameToReadResponseIdentifier.Get(params.ObjectName)

	return common.ParseResult(
		resp,
		common.MakeRecordsFunc(responseFieldName),
		getNextRecordURL(url),
		associations.CreateDataMarshallerWithAssociations(ctx,
			c.Base, common.ObjectName(params.ObjectName), params.AssociatedObjects, identifier,
		),
		params.Fields,
	)
}

// nolint:nestif
func addTimeFilterParams(params common.ReadParams, url *urlbuilder.URL) {
	// Zoom API uses "from" and "to" query parameters with date format YYYY-MM-DD.
	// Reference: https://developers.zoom.us/docs/api/meetings/#tag/archiving/get/archive_files
	if incrementalObjects.Has(params.ObjectName) {
		// Some objects require mandatory from/to parameters
		if mandatoryDateObjects.Has(params.ObjectName) {
			// Set default date range to last 29 days if not provided
			startDate := time.Now().AddDate(0, 0, -29)
			endDate := time.Now()

			if !params.Since.IsZero() {
				startDate = params.Since
			}

			if !params.Until.IsZero() {
				endDate = params.Until
			}

			url.WithQueryParam("from", datautils.Time.FormatDateOnly(startDate))
			url.WithQueryParam("to", datautils.Time.FormatDateOnly(endDate))
		} else {
			if !params.Since.IsZero() {
				url.WithQueryParam("from", datautils.Time.FormatDateOnly(params.Since))
			}

			if !params.Until.IsZero() {
				url.WithQueryParam("to", datautils.Time.FormatDateOnly(params.Until))
			}
		}
	}
}

func (c *Connector) fetchMyselfUserId(ctx context.Context) (string, error) {
	url, err := c.GetUserSelfUrl()
	if err != nil {
		return "", err
	}

	resp, err := c.Base.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return "", err
	}

	body, ok := resp.Body()
	if !ok {
		return "", fmt.Errorf("%w: user-self introspect endpoint returned nothing", common.ErrEmptyJSONHTTPResponse)
	}

	return jsonquery.New(body).StringRequired("id")
}
