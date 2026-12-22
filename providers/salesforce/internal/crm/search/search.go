package search

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

func (s Strategy) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	// Additional parameter validation.
	if params.Limit != 0 {
		return nil, common.ErrPaginationControl
	}

	builder, err := makeSOQL(params)
	if err != nil {
		return nil, err
	}

	soql := builder.Build()

	url, err := s.buildSearchURL(params, soql)
	if err != nil {
		return nil, err
	}

	rsp, err := s.base.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	readParams := params.ToReadParams()

	return common.ParseResultFiltered(readParams,
		rsp,
		reader.GetRecords,
		reader.MakeFilterRecords(soql),
		reader.MakeDataMarshaller(readParams),
		params.Fields,
	)
}

func (s Strategy) buildSearchURL(params *common.SearchParams, soql core.Soql) (*urlbuilder.URL, error) {
	if len(params.NextPage) != 0 {
		// If NextPage is set, then we're reading the next page of results.
		// All that matters is the NextPage URL, the fields are ignored.
		return s.getModuleURL(params.NextPage.String())
	}

	// If NextPage is not set, then we're reading the first page of results.
	// We need to construct the SOQL query and then make the request.
	url, err := s.getQueryURL(core.QueryEndpoint(params.RawFilter != nil))
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("q", soql.Query)

	return url, nil
}
