package salesforce

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

// BulkRead launches async Query job for bulk reading.
// It is similar to BulkQuery. Check it for more info.
//
// Usage example:
//
//	BulkRead(ctx, common.ReadParams{
//		ObjectName: "accounts",
//		Since: time.Now().Add(-15 * time.Minute)
//		Deleted: true,
//	})
func (c *Connector) BulkRead(ctx context.Context, params common.ReadParams) (*GetJobInfoResult, error) {
	if err := params.ValidateParams(true); err != nil {
		return nil, err
	}

	soql, err := reader.NewSoqlBuilder(params, c.GetTimestampColumn(common.ObjectName(params.ObjectName)))
	if err != nil {
		return nil, err
	}
	// Note: if params.Deleted is set to true query will return only removed items.

	query := soql.Build()

	return c.BulkQuery(ctx, query.Query, params.Deleted)
}
