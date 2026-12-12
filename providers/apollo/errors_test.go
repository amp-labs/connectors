package apollo

import (
	"errors"
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
)

func TestInterpretError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		status        int
		body          string
		wantRetryable bool
		wantCaller    bool
	}{
		{
			name:          "422 connection timed out is retryable",
			status:        http.StatusUnprocessableEntity,
			body:          `{"error":"Something's wrong with your API request. Connection timed out"}`,
			wantRetryable: true,
		},
		{
			name:          "422 request timed out is retryable",
			status:        http.StatusUnprocessableEntity,
			body:          `{"error":"Something's wrong with your API request. request timed out"}`,
			wantRetryable: true,
		},
		{
			name:       "422 with another message is a caller error",
			status:     http.StatusUnprocessableEntity,
			body:       `{"error":"Invalid parameter"}`,
			wantCaller: true,
		},
		{
			name:       "422 with a non-JSON body is a caller error",
			status:     http.StatusUnprocessableEntity,
			body:       `Connection timed out`,
			wantCaller: true,
		},
		{
			name:       "400 with a timeout message is a caller error",
			status:     http.StatusBadRequest,
			body:       `{"error":"Connection timed out"}`,
			wantCaller: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := interpretError(&http.Response{StatusCode: tt.status, Header: http.Header{}}, []byte(tt.body))

			if got := errors.Is(err, common.ErrRetryable); got != tt.wantRetryable {
				t.Errorf("errors.Is(err, ErrRetryable) = %v, want %v (err: %v)", got, tt.wantRetryable, err)
			}

			if got := errors.Is(err, common.ErrCaller); got != tt.wantCaller {
				t.Errorf("errors.Is(err, ErrCaller) = %v, want %v (err: %v)", got, tt.wantCaller, err)
			}

			var httpErr *common.HTTPError
			if !errors.As(err, &httpErr) || httpErr.Status != tt.status {
				t.Errorf("want *common.HTTPError with status %d, got %v", tt.status, err)
			}
		})
	}
}
