package brex

import (
	"context"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/brex/metadata"
)

const (
	// pageSize is Brex's default page size; most list endpoints accept up to 1000.
	pageSize = "100"
)

func (c *Connector) buildReadRequest(ctx context.Context, params common.ReadParams) (*http.Request, error) {
	path, err := metadata.Schemas.LookupURLPath(c.Module(), params.ObjectName)
	if err != nil {
		return nil, err
	}

	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	if !unpaginatedObjects.Has(params.ObjectName) {
		url.WithQueryParam("limit", pageSize)

		if params.NextPage != "" {
			url.WithQueryParam("cursor", params.NextPage.String())
		}
	}

	if !params.Since.IsZero() {
		if param, ok := sinceParamMap[params.ObjectName]; ok {
			url.WithQueryParam(param, datautils.Time.FormatRFC3339inUTC(params.Since))
		}
	}

	return http.NewRequestWithContext(ctx, http.MethodGet, url.String(), nil)
}

func (c *Connector) parseReadResponse(
	ctx context.Context,
	params common.ReadParams,
	request *http.Request,
	response *common.JSONHTTPResponse,
) (*common.ReadResult, error) {
	return common.ParseResult(
		response,
		extractRecords,
		getNextRecordsCursor,
		common.GetMarshaledData,
		params.Fields,
	)
}
