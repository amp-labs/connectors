package salesforce

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/composite"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

// GetRecordsByIds returns records matching identifiers.
func (c *Connector) GetRecordsByIds( // nolint:revive
	ctx context.Context,
	objectName string,
	ids []string,
	fields []string,
	associations []string,
) (*common.BatchReadResult, error) {
	// Sanitize method arguments.
	config := recordsByIDsParams{
		ObjectName:        objectName,
		Fields:            datautils.NewSetFromList(fields),
		AssociatedObjects: associations,
		RecordIdentifiers: datautils.NewSetFromList(ids),
	}

	if err := config.ValidateParams(true); err != nil {
		return nil, err
	}

	builder, err := reader.NewSoqlBuilder(config.ReadParams, c.GetTimestampColumn(common.ObjectName(config.ObjectName)))
	if err != nil {
		return nil, err
	}

	soql := builder.
		WithIDs(config.RecordIdentifiers.List()).
		Build()

	url, err := c.buildReadByIdentifierURL(soql)
	if err != nil {
		return nil, err
	}

	rsp, err := composite.DoGet(ctx, c.crmAdapter.Base, url)
	if err != nil {
		return nil, err
	}

	readResult, err := common.ParseResultFiltered(config.ReadParams,
		rsp,
		reader.GetRecords,
		reader.MakeFilterRecords(soql),
		reader.MakeDataMarshaller(config.ReadParams),
		config.Fields,
	)
	if err != nil {
		return nil, err
	}

	result := common.NewBatchReadResult(readResult.Data)
	result.ReportMissingIds(ids)

	return result, nil
}

type recordsByIDsParams struct {
	common.ReadParams

	RecordIdentifiers datautils.Set[string]
}

func (c *Connector) buildReadByIdentifierURL(soql core.Soql) (*urlbuilder.URL, error) {
	// Requesting record identifiers using SOQL query.
	// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_query.htm
	url, err := c.getRestApiURL("query")
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("q", soql.Query)

	return url, nil
}
