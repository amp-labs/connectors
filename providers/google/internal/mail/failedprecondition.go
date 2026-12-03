package mail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/amp-labs/amp-common/retry"
	"github.com/amp-labs/connectors/common"
)

const (
	// getMessageAttempts is how many times getMessage sends messages.get: the first call plus 3 retries.
	getMessageAttempts = 4

	getMessageBaseDelay     = time.Second
	getMessageMaxDelay      = 4 * time.Second
	getMessageBackoffFactor = 2
)

// getMessageBackoff spaces getMessage's retries: up to 1s, 2s and 4s, with full jitter. Tests shorten it.
var getMessageBackoff = retry.ExpBackoff{ //nolint:gochecknoglobals
	Base:   getMessageBaseDelay,
	Max:    getMessageMaxDelay,
	Factor: getMessageBackoffFactor,
}

// getMessage sends messages.get and retries it when Gmail returns 400 failedPrecondition, which Gmail
// sometimes returns for a message that loads fine on another try. Other errors are returned at once.
func (a *Adapter) getMessage(ctx context.Context, url string) (*common.JSONHTTPResponse, error) {
	return retry.DoValue(ctx, func(ctx context.Context) (*common.JSONHTTPResponse, error) {
		resp, err := a.JSONHTTPClient().Get(ctx, url)
		if err != nil && !isFailedPrecondition(err) {
			return nil, retry.Abort(err)
		}

		return resp, err
	}, retry.WithAttempts(getMessageAttempts), retry.WithBackoff(getMessageBackoff))
}

// isFailedPrecondition reports whether err is a Gmail 400 with reason failedPrecondition.
func isFailedPrecondition(err error) bool {
	httpErr, ok := errors.AsType[*common.HTTPError](err)
	if !ok || httpErr.Status != http.StatusBadRequest {
		return false
	}

	var body ErrorResponse

	if json.Unmarshal(httpErr.Body, &body) != nil {
		return false
	}

	for _, detail := range body.Error.Errors {
		if detail.Reason == "failedPrecondition" {
			return true
		}
	}

	return false
}
