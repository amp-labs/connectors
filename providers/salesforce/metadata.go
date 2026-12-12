package salesforce

import (
	"context"

	"github.com/amp-labs/connectors/common"
)

// ListObjectMetadata returns object metadata for each object name provided.
func (c *Connector) ListObjectMetadata(
	ctx context.Context,
	objectNames []string,
) (*common.ListObjectMetadataResult, error) {
	if len(objectNames) == 0 {
		return nil, common.ErrMissingObjects
	}

	if c.crmAdapter != nil {
		return c.crmAdapter.ListObjectMetadata(ctx, objectNames)
	}

	if c.isPardotModule() {
		return c.pardotAdapter.ListObjectMetadata(ctx, objectNames)
	}

	return nil, common.ErrNotImplemented
}

func (c *Connector) UpsertMetadata(
	ctx context.Context, params *common.UpsertMetadataParams,
) (*common.UpsertMetadataResult, error) {
	if c.crmAdapter != nil {
		return c.crmAdapter.UpsertMetadata(ctx, params)
	}

	return nil, common.ErrNotImplemented
}

func (c *Connector) DeleteMetadata(
	ctx context.Context, params *common.DeleteMetadataParams,
) (*common.DeleteMetadataResult, error) {
	if c.crmAdapter != nil {
		return c.crmAdapter.DeleteMetadata(ctx, params)
	}

	return nil, common.ErrNotImplemented
}
