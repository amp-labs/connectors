package composite

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/spyzhov/ajson"
)

// MaxUrlSizeLimit is a recommended maximum size of a get URL endpoint.
// https://help.salesforce.com/s/articleView?id=000386264&type=1
const MaxUrlSizeLimit = 10 // TODO must be set to 2_000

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

func DoGet(ctx context.Context, base *core.Base, urlWithSoql *urlbuilder.URL) (*common.JSONHTTPResponse, error) {
	if url := urlWithSoql.String(); len(url) < MaxUrlSizeLimit {
		// No need to use composite API.
		// SOQL query param didn't explode the url length.
		return base.JSONHTTPClient().Get(ctx, url)
	}

	// URL is too long, fallback to the composite API,
	// which is the purpose of this package.

	referenceId := "request_with_long_url"
	relative := urlWithSoql.Relative()
	responses, err := DoRequests(ctx, base, []Request{{
		ReferenceId: referenceId,
		Method:      http.MethodGet,
		URL:         relative,
	}}, true) // TODO should it be all or none?
	if err != nil {
		return nil, err
	}

	if len(responses) != 1 {
		// TODO return an error
	}

	// TODO how errors should be handled here.

	response := responses[0]
	jsonBody, err := ajson.Unmarshal(response.Body)
	if err != nil {
		// TODO enhance error
		return nil, err
	}

	return common.NewJsonHttpResponse(response.Body, response.HttpStatusCode, response.getHeaders(), jsonBody), nil
}

func (r Response) getHeaders() http.Header {
	headers := make(http.Header)
	for key, value := range r.HttpHeaders {
		headers[key] = []string{value}
	}

	return headers
}
