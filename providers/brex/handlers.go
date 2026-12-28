package brex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/brex/internal/metadata"
	"github.com/google/uuid"
)

func (c *Connector) buildReadRequest(ctx context.Context, params common.ReadParams) (*http.Request, error) {
	if params.NextPage != "" {
		// Next page token is a full URL.
		return http.NewRequestWithContext(ctx, http.MethodGet, params.NextPage.String(), nil)
	}

	path, err := metadata.Catalog.ReadPath(params.ObjectName)
	if err != nil {
		return nil, err
	}

	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	if !unpaginatedObjects.Has(params.ObjectName) {
		url.WithQueryParam("limit", pageSize.Get(params.ObjectName))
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
	nextPage := nextRecordsURL(params.ObjectName, request.URL)

	if timeField, ok := timeFilterFields[params.ObjectName]; ok {
		return common.ParseResultFiltered(
			params,
			response,
			common.MakeRecordsFunc(recordsPath.Get(params.ObjectName)),
			readhelper.MakeTimeFilterFunc(
				// Brex documents the order only as "chronological", without naming the timestamp,
				// so every page is read.
				readhelper.Unordered,
				readhelper.NewTimeBoundary(),
				timeField,
				time.RFC3339,
				nextPage,
			),
			common.MakeMarshaledDataFunc(nil),
			params.Fields,
		)
	}

	return common.ParseResult(
		response,
		common.ExtractRecordsFromPath(recordsPath.Get(params.ObjectName)),
		nextPage,
		common.GetMarshaledData,
		params.Fields,
	)
}

func (c *Connector) buildWriteRequest(ctx context.Context, params common.WriteParams) (*http.Request, error) {
	if params.RecordId == "" && updateOnlyObjects.Has(params.ObjectName) {
		return nil, fmt.Errorf("%w: %s can only be updated, not created",
			common.ErrOperationNotSupportedForObject, params.ObjectName)
	}

	path, err := metadata.Catalog.ReadPath(params.ObjectName)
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
