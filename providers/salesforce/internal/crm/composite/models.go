package composite

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/httpkit"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

// MaxUrlSizeLimit is a recommended maximum size of a get URL endpoint.
// https://help.salesforce.com/s/articleView?id=000386264&type=1
const MaxUrlSizeLimit = 2_000

// https://developer.salesforce.com/docs/platform/api-rest/guide/requests-composite.html
type requestFormat struct {
	// If the value is true, the entire composite request is rolled back.
	// If the value is false, the remaining subrequests that don’t depend on the failed subrequest are executed.
	// In either case, the top-level request returns HTTP 200 and includes responses for each subrequest.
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
	}}, false)
	if err != nil {
		return nil, err
	}

	if len(responses) != 1 {
		return nil, fmt.Errorf(
			"%w: sent a composite API with 1 request but received %v responses instead of 1",
			common.ErrBadProviderResponse, len(responses),
		)
	}

	response := responses[0]

	if !httpkit.Status2xx(response.HttpStatusCode) {
		headers := response.getHeaders()
		if headers.Get("Content-Type") == "" {
			headers.Set("Content-Type", "application/json")
		}

		err = base.ErrorHandler(&http.Response{
			StatusCode: response.HttpStatusCode,
			Header:     headers,
		}, response.Body)

		return nil, err
	}

	return common.NewJsonHttpResponse(response.Body, response.HttpStatusCode, response.getHeaders()), nil
}

func (r Response) getHeaders() http.Header {
	headers := make(http.Header)
	for key, value := range r.HttpHeaders {
		headers[key] = []string{value}
	}

	return headers
}
