package shared

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/amp-labs/amp-common/retry"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/logging"
)

const (
	// failedPreconditionAttempts is how many times a GET is sent: the first try plus 3 retries.
	failedPreconditionAttempts = 4

	failedPreconditionBaseDelay     = time.Second
	failedPreconditionMaxDelay      = 4 * time.Second
	failedPreconditionBackoffFactor = 2
)

// failedPreconditionBackoff spaces the retries: 1s, 2s and 4s. Tests shorten it.
var failedPreconditionBackoff = retry.ExpBackoff{ //nolint:gochecknoglobals
	Base:   failedPreconditionBaseDelay,
	Max:    failedPreconditionMaxDelay,
	Factor: failedPreconditionBackoffFactor,
}

// errFailedPreconditionResponse marks an attempt that got a 400 failedPrecondition, so retry.DoValue
// sends the request again.
var errFailedPreconditionResponse = errors.New("google: 400 failedPrecondition")

// NewFailedPreconditionRetryClient wraps client so that a GET that Google answers with 400
// failedPrecondition is sent again, up to 3 more times. Google sometimes returns it for a request that
// succeeds on another try (ENG-4518). After the last retry the 400 response is returned as is, so the
// caller's usual error handling applies. Other methods are sent once, because a write may not be safe
// to repeat.
func NewFailedPreconditionRetryClient(client common.AuthenticatedHTTPClient) common.AuthenticatedHTTPClient {
	if client == nil {
		return nil
	}

	return &failedPreconditionRetryClient{AuthenticatedHTTPClient: client}
}

type failedPreconditionRetryClient struct {
	common.AuthenticatedHTTPClient
}

func (c *failedPreconditionRetryClient) Do(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		return c.AuthenticatedHTTPClient.Do(req)
	}

	var lastResponse *http.Response

	// retry.DoValue runs each attempt on a context it cancels once the attempt returns, so the request
	// keeps its own context; otherwise the caller couldn't read the response body.
	resp, err := retry.DoValue(req.Context(), func(ctx context.Context) (*http.Response, error) {
		resp, err := c.AuthenticatedHTTPClient.Do(req)
		if err != nil {
			return nil, retry.Abort(err)
		}

		failed, err := isFailedPreconditionResponse(resp)
		if err != nil {
			return nil, retry.Abort(err)
		}

		// Logs every retry and whether it succeeded, so prod shows how long a failedPrecondition lasts.
		if attempt := retry.Attempt(ctx); attempt > 0 {
			logging.Logger(ctx).Warn("google: retried GET after 400 failedPrecondition",
				"url", req.URL.String(),
				"retry", attempt,
				"stillFailedPrecondition", failed,
			)
		}

		if failed {
			lastResponse = resp

			return nil, errFailedPreconditionResponse
		}

		return resp, nil
	},
		retry.WithAttempts(failedPreconditionAttempts),
		retry.WithBackoff(failedPreconditionBackoff),
		retry.WithJitter(retry.WithoutJitter),
	)
	if errors.Is(err, errFailedPreconditionResponse) {
		return lastResponse, nil
	}

	return resp, err
}

// isFailedPreconditionResponse reports whether resp is a 400 with reason failedPrecondition. It reads
// the body of a 400 and puts it back, so the caller can still read it.
func isFailedPreconditionResponse(resp *http.Response) (bool, error) {
	if resp.StatusCode != http.StatusBadRequest {
		return false, nil
	}

	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if err != nil {
		return false, err
	}

	resp.Body = io.NopCloser(bytes.NewReader(body))

	return hasFailedPreconditionReason(body), nil
}

// hasFailedPreconditionReason reports whether body is a Google error with reason failedPrecondition.
func hasFailedPreconditionReason(body []byte) bool {
	var parsed googleErrorBody

	if json.Unmarshal(body, &parsed) != nil {
		return false
	}

	for _, e := range parsed.Error.Errors {
		if e.Reason == "failedPrecondition" {
			return true
		}
	}

	return false
}
