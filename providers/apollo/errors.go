package apollo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/amp-labs/connectors/common"
)

// timedOutMessage is part of the message Apollo sends with a 422 when the request timed out on its side.
// Seen in production responses:
//
//	{"error":"Something's wrong with your API request. Connection timed out"}
//	{"error":"Something's wrong with your API request. request timed out"}
const timedOutMessage = "timed out"

type errorResponse struct {
	Error string `json:"error"`
}

// interpretError marks Apollo's 422 timeout responses as retryable.
// Apollo uses 422 both for invalid requests and for timeouts on its side, and only the
// message tells them apart. Without this, the default mapping makes every 422 ErrCaller,
// which callers treat as a request that will fail again on retry.
// Every other response uses the default mapping.
func interpretError(res *http.Response, body []byte) error {
	if res.StatusCode == http.StatusUnprocessableEntity && isTimeout(body) {
		return common.NewHTTPError(res.StatusCode, body, common.GetResponseHeaders(res),
			fmt.Errorf("%w: %s", common.ErrRetryable, string(body)))
	}

	return common.InterpretError(res, body)
}

func isTimeout(body []byte) bool {
	var resp errorResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return false
	}

	return strings.Contains(strings.ToLower(resp.Error), timedOutMessage)
}
