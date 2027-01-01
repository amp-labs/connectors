package ads

import (
	"context"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/linkedin/internal/shared"
)

// Read uses the generic reader for every object except adAnalytics.
// The generic reader sends one request per page, but LinkedIn allows only 20 metrics per adAnalytics
// request, so a page with more metrics takes several requests that are joined into one result.
func (c *Adapter) Read(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if params.ObjectName == objectAdAnalytics {
		return c.readAnalytics(ctx, params)
	}

	return c.Reader.Read(ctx, params)
}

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
	return common.ParseResult(
		response,
		common.ExtractRecordsFromPath("elements"),
		makeNextRecord(params.ObjectName),
		common.GetMarshaledData,
		params.Fields,
	)
}
