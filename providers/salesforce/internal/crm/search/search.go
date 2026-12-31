package search

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/composite"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

func (s Strategy) Search(ctx context.Context, params *common.SearchParams) (*common.SearchResult, error) {
	token, err := reader.NewNextPageToken(params.NextPage)
	if err != nil {
		return nil, err
	}

	url, err := s.buildSearchURL(params, token)
	if err != nil {
		return nil, err
	}

	soqlBuilder, err := makeSOQL(params, token)
	if err != nil {
		return nil, err
	}

	soql := soqlBuilder.Build()
	url.WithQueryParam("q", soql.Query)

	rsp, err := composite.DoGet(ctx, s.base, url)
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

func (s Strategy) buildSearchURL(params *common.SearchParams, token *reader.NextPageToken) (*urlbuilder.URL, error) {
	if token.Value != "" && token.AfterId == "" {
		// If NextPage is set, then we're reading the next page of results.
		// All that matters is the NextPage URL, the fields are ignored.
		return s.getModuleURL(token.Value)
	}

	// If NextPage is not set, then we're reading the first page of results.
	// We need to construct the SOQL query and then make the request.
	return s.getQueryURL(core.QueryEndpoint(params.RawFilter != nil))
}
