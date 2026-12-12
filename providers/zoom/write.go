package zoom

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
	"github.com/spyzhov/ajson"
)

func (c *Connector) Write(ctx context.Context, params common.WriteParams) (*common.WriteResult, error) { //nolint:funlen
	err := params.ValidateParams()
	if err != nil {
		return nil, err
	}

	if !core.SupportedObjectsByWrite.Has(params.ObjectName) {
		return nil, common.ErrOperationNotSupportedForObject
	}

	var write common.WriteMethod

	url, err := c.GetWriteURL(params.ObjectName)
	if err != nil {
		return nil, err
	}

	if len(params.RecordId) == 0 {
		// writing to the entity without id means creating a new record.
		write = c.JSONHTTPClient().Post
	} else {
		write = c.JSONHTTPClient().Put

		url.AddPath(params.RecordId)
	}

	res, err := write(ctx, url.String(), params.RecordData)
	if err != nil {
		return nil, err
	}

	body, ok := res.Body()
	if !ok {
		return &common.WriteResult{
			Success: true,
		}, nil
	}

	recordIdPath := objectNameToWriteResponseIdentifier.Get(params.ObjectName)

	// write response with payload
	return constructWriteResult(body, recordIdPath, params)
}

func constructWriteResult(body *ajson.Node,
	recordIdLocation string,
	params common.WriteParams,
) (*common.WriteResult, error) {
	recordID, err := jsonquery.New(body).TextWithDefault(recordIdLocation, params.RecordId)
	if err != nil {
		return nil, err
	}

	data, err := jsonquery.Convertor.ObjectToMap(body)
	if err != nil {
		return nil, err
	}

	return &common.WriteResult{
		Success:  true,
		RecordId: recordID,
		Errors:   nil,
		Data:     data,
	}, nil
}
