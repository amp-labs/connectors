package composite

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

// https://developer.salesforce.com/docs/platform/api-rest/guide/requests-composite.html
type requestFormat struct {
	AllOrNone        bool      `json:"allOrNone"`
	CompositeRequest []Request `json:"compositeRequest"`
}

// Request describes a single endpoint API call.
// https://developer.salesforce.com/docs/platform/api-rest/guide/requests-composite.html#composite-subrequest
type Request struct {
	// ReferenceId allows us to map the result to the original request
	ReferenceId string `json:"referenceId"`
	Method      string `json:"method"`
	URL         string `json:"url"`
	Body        any    `json:"body,omitempty"`
}

// https://developer.salesforce.com/docs/platform/api-rest/guide/responses-composite.html
type responseFormat struct {
	CompositeResponse []Response `json:"compositeResponse"`
}

// Response describes the result of single Request.
// https://developer.salesforce.com/docs/platform/api-rest/guide/resources-composite-subrequest-result.html
type Response struct {
	// ReferenceId comes from the original request
	ReferenceId    string            `json:"referenceId"`
	Body           json.RawMessage   `json:"body"`
	HttpHeaders    map[string]string `json:"httpHeaders"`    //nolint:revive
	HttpStatusCode int               `json:"httpStatusCode"` //nolint:revive
}

// DoRequests performs a request to Salesforce Composite API where each Request is bundled together.
func DoRequests(ctx context.Context, base *core.Base, requests []Request, allOrNone bool) ([]Response, error) {
	// Construct endpoint for the request
	url, err := base.GetCompositeUrl()
	if err != nil {
		return nil, err
	}

	// Make the request
	payload := requestFormat{
		CompositeRequest: requests,
		AllOrNone:        allOrNone,
	}

	response, err := base.JSONHTTPClient().Post(ctx, url.String(), payload)
	if err != nil {
		return nil, err
	}

	result, err := common.UnmarshalJSON[responseFormat](response)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling response from JSON: %w", err)
	}

	return result.CompositeResponse, nil
}
