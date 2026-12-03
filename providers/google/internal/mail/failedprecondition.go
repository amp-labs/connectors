package mail

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/logging"
)

// failedPreconditionRetries is how many times messages.get is retried after a 400 failedPrecondition.
const failedPreconditionRetries = 3

// failedPreconditionRetryDelay is the wait before the first retry. Each later retry waits twice as long,
// so the retries wait 1s, 2s and 4s. Tests shorten it.
var failedPreconditionRetryDelay = time.Second //nolint:gochecknoglobals

// isFailedPrecondition reports whether err is a Gmail 400 with reason failedPrecondition. Gmail
// sometimes returns it for a message that loads fine on another try.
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

// retryFailedPrecondition sends messages.get again after it returned 400 failedPrecondition, up to
// failedPreconditionRetries times. It returns the first response that isn't a failedPrecondition, or
// the last error.
func (a *Adapter) retryFailedPrecondition(
	ctx context.Context, url, messageId string, err error,
) (*common.JSONHTTPResponse, error) {
	delay := failedPreconditionRetryDelay

	for attempt := 1; attempt <= failedPreconditionRetries; attempt++ {
		logging.Logger(ctx).Warn(
			"gmail: messages.get returned failedPrecondition, retrying",
			"messageId", messageId,
			"attempt", attempt,
			"delay", delay,
		)

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}

		var resp *common.JSONHTTPResponse

		resp, err = a.JSONHTTPClient().Get(ctx, url)
		if !isFailedPrecondition(err) {
			return resp, err
		}

		delay *= 2
	}

	return nil, err
}
