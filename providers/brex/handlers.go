package brex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/brex/metadata"
	"github.com/google/uuid"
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

func (c *Connector) buildWriteRequest(ctx context.Context, params common.WriteParams) (*http.Request, error) {
	if params.RecordId == "" && updateOnlyObjects.Has(params.ObjectName) {
		return nil, fmt.Errorf("%w: %s can only be updated, not created",
			common.ErrOperationNotSupportedForObject, params.ObjectName)
	}

	path, err := metadata.Schemas.LookupURLPath(c.Module(), params.ObjectName)
	if err != nil {
		return nil, err
	}

	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	method := http.MethodPost

	if params.RecordId != "" {
		url.AddPath(params.RecordId)

		method = http.MethodPut
	}

	body, err := json.Marshal(params.RecordData)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	// Brex requires an Idempotency-Key on most creates and some updates, and ignores it elsewhere.
	req.Header.Set("Idempotency-Key", uuid.NewString())

	return req, nil
}

func (c *Connector) parseWriteResponse(
	ctx context.Context,
	params common.WriteParams,
	request *http.Request,
	response *common.JSONHTTPResponse,
) (*common.WriteResult, error) {
	body, ok := response.Body()
	if !ok {
		return &common.WriteResult{Success: true, RecordId: params.RecordId}, nil
	}

	idField, ok := recordIDFields[params.ObjectName]
	if !ok {
		idField = "id"
	}

	recordID, err := jsonquery.New(body).StrWithDefault(idField, params.RecordId)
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
		Data:     data,
	}, nil
}
