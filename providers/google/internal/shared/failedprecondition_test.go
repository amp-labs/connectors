package shared

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amp-labs/amp-common/retry"
)

const (
	failedPreconditionBody = `{"error":{"code":400,"message":"Precondition check failed.",` +
		`"errors":[{"message":"Precondition check failed.","domain":"global","reason":"failedPrecondition"}],` +
		`"status":"FAILED_PRECONDITION"}}`
	invalidArgumentBody = `{"error":{"code":400,"message":"Invalid id value",` +
		`"errors":[{"message":"Invalid id value","domain":"global","reason":"invalidArgument"}],` +
		`"status":"INVALID_ARGUMENT"}}`
	okBody = `{"id":"1"}`
)

func init() {
	failedPreconditionBackoff = retry.ExpBackoff{Base: time.Millisecond, Max: time.Millisecond, Factor: 1}
}

func TestFailedPreconditionRetryClient(t *testing.T) { //nolint:funlen
	t.Parallel()

	tests := []struct {
		name   string
		method string
		// failures is how many requests get errorBody before the server answers 200.
		failures     int64
		errorBody    string
		expectCalls  int64
		expectStatus int
		expectBody   string
	}{
		{
			name:         "failedPrecondition once, then 200",
			method:       http.MethodGet,
			failures:     1,
			errorBody:    failedPreconditionBody,
			expectCalls:  2,
			expectStatus: http.StatusOK,
			expectBody:   okBody,
		},
		{
			name:         "failedPrecondition until the last retry, then 200",
			method:       http.MethodGet,
			failures:     failedPreconditionAttempts - 1,
			errorBody:    failedPreconditionBody,
			expectCalls:  failedPreconditionAttempts,
			expectStatus: http.StatusOK,
			expectBody:   okBody,
		},
		{
			name:         "failedPrecondition on every retry returns the last 400 with its body",
			method:       http.MethodGet,
			failures:     failedPreconditionAttempts,
			errorBody:    failedPreconditionBody,
			expectCalls:  failedPreconditionAttempts,
			expectStatus: http.StatusBadRequest,
			expectBody:   failedPreconditionBody,
		},
		{
			name:         "other 400 is not retried",
			method:       http.MethodGet,
			failures:     1,
			errorBody:    invalidArgumentBody,
			expectCalls:  1,
			expectStatus: http.StatusBadRequest,
			expectBody:   invalidArgumentBody,
		},
		{
			name:         "POST is not retried",
			method:       http.MethodPost,
			failures:     1,
			errorBody:    failedPreconditionBody,
			expectCalls:  1,
			expectStatus: http.StatusBadRequest,
			expectBody:   failedPreconditionBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int64

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if calls.Add(1) <= tt.failures {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(tt.errorBody))

					return
				}

				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(okBody))
			}))
			t.Cleanup(srv.Close)

			client := NewFailedPreconditionRetryClient(srv.Client())

			req, err := http.NewRequestWithContext(t.Context(), tt.method, srv.URL, nil)
			if err != nil {
				t.Fatalf("failed to build request: %v", err)
			}

			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			t.Cleanup(func() { _ = resp.Body.Close() })

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("failed to read body: %v", err)
			}

			if got := calls.Load(); got != tt.expectCalls {
				t.Errorf("expected %d requests, got %d", tt.expectCalls, got)
			}

			if resp.StatusCode != tt.expectStatus {
				t.Errorf("expected status %d, got %d", tt.expectStatus, resp.StatusCode)
			}

			if string(body) != tt.expectBody {
				t.Errorf("expected body %q, got %q", tt.expectBody, string(body))
			}
		})
	}
}
