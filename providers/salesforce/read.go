package salesforce

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/composite"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

const defaultSOQLPageSize = 2000

// Read reads data from Salesforce. By default, it will read all rows (backfill). However, if Since is set,
// it will read only rows that have been updated since the specified time.
func (c *Connector) Read(ctx context.Context, params common.ReadParams) (*common.ReadResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	if c.isPardotModule() {
		return c.pardotAdapter.Read(ctx, params)
	}

	token, err := reader.NewNextPageToken(params.NextPage)
	if err != nil {
		return nil, err
	}

	url, err := c.buildReadUrl(token, params.RawFilter)
	if err != nil {
		return nil, err
	}

	soqlBuilder, err := c.buildReadSOQL(params, token)
	if err != nil {
		return nil, err
	}

	soql := soqlBuilder.Build()
	url.WithQueryParam("q", soql.Query)

	rsp, err := composite.DoGet(ctx, c.crmAdapter.Base, url)
	if err != nil {
		return nil, err
	}

	return common.ParseResultFiltered(params,
		rsp,
		reader.GetRecords,
		reader.MakeFilterRecords(soql),
		reader.MakeDataMarshaller(params),
		params.Fields,
	)
}

func (c *Connector) buildReadUrl(token *reader.NextPageToken, filter *common.RawFilter) (*urlbuilder.URL, error) {
	if token.Value != "" && token.AfterId == "" {
		// If NextPage is set, then we're reading the next page of results.
		// All that matters is the NextPage URL, the fields are ignored.
		return c.getDomainURL(token.Value)
	}

	// Otherwise we're reading the first page of a query: either the first page of the read,
	// or the first page after a capped query ran out (see continueCappedRead).
	// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_query.htm
	return c.getRestApiURL(core.QueryEndpoint(filter != nil))
}

// Caps the query at pageSize rows, sorted by Id, starting after afterID when it is set.
// A SOQL LIMIT caps the whole query, not one batch of it, so a capped query ends the read early
// unless the read resumes after the last Id it returned (see continueCappedRead).
func (c *Connector) buildReadSOQL(params common.ReadParams, token *reader.NextPageToken) (*core.SOQLBuilder, error) {
	soql, err := reader.NewSoqlBuilder(params, c.GetTimestampColumn(common.ObjectName(params.ObjectName)))
	if err != nil {
		return nil, err
	}

	if token.AfterId != "" {
		soql.Where("Id > '" + token.AfterId + "'")
	}

	if params.PageSize > 0 || token.AfterId != "" {
		soql.OrderBy("Id")
	}

	if params.PageSize > 0 {
		soql.Limit(int64(params.PageSize))
	}

	return soql, nil
}

// DeployApexTriggersForFilteredRead builds and deploys filtered-read apex triggers
// (datetime indicator) for the given trigger params. Each trigger sets a timestamp
// field to System.now() when any watched field changes.
func (c *Connector) DeployApexTriggersForFilteredRead( //nolint:unused
	ctx context.Context,
	triggerParams map[common.ObjectName]*ApexTriggerParams,
) (*DeployApexTriggersResult, error) {
	if len(triggerParams) == 0 {
		return &DeployApexTriggersResult{
			Results: make(map[common.ObjectName]*ApexTriggerResult),
			Errors:  make(map[common.ObjectName]error),
		}, nil
	}

	zipDataMap, err := buildApexTriggerZips(ctx, triggerParams)
	if err != nil {
		return nil, err
	}

	return c.deployApexTriggers(ctx, triggerParams, zipDataMap)
}

func (c *Connector) DefaultPageSize() int {
	return defaultSOQLPageSize
}
