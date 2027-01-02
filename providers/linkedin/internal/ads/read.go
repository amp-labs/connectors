package ads

import (
	"context"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/linkedin/internal/shared"
)

func (c *Adapter) buildReadRequest(ctx context.Context, params common.ReadParams) (*http.Request, error) {
	url, err := c.buildReadURL(params)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("LinkedIn-Version", shared.LinkedInVersion) // nolint:canonicalheader
	req.Header.Add("X-Restli-Protocol-Version", shared.ProtocolVersion)

	return req, nil
}

func (c *Adapter) parseReadResponse(
	ctx context.Context,
	params common.ReadParams,
	request *http.Request,
	response *common.JSONHTTPResponse,
) (*common.ReadResult, error) {
	if params.ObjectName == objectAdAnalytics {
		// ParseResult would end the read at a page without rows, but older dates may still have some.
		return common.ParseResultFiltered(
			params,
			response,
			c.analyticsRecords(ctx, params),
			dropIncompleteAnalytics,
			common.MakeMarshaledDataFunc(nil),
			params.Fields,
		)
	}

	return common.ParseResult(
		response,
		common.ExtractRecordsFromPath("elements"),
		makeNextRecord(params),
		common.GetMarshaledData,
		params.Fields,
	)
}
