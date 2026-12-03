package mail

import (
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amp-labs/amp-common/retry"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func init() {
	getMessageBackoff = retry.ExpBackoff{Base: time.Millisecond, Max: time.Millisecond, Factor: 1}
}

func TestGetMessageRetriesFailedPrecondition(t *testing.T) { //nolint:funlen
	t.Parallel()

	responseMessageOK1 := testutils.DataFromFile(t, "records-by-ids/message-ok-1.json")
	errorFailedPrecondition := testutils.DataFromFile(t, "records-by-ids/error-failed-precondition.json")
	errorInvalidArgument := testutils.DataFromFile(t, "records-by-ids/error-invalid-argument.json")

	const idOK1 = "19dbd733d5637396"

	tests := []struct {
		name string
		// failures is how many requests fail with errorBody before the message loads.
		failures      int64
		errorBody     []byte
		expectCalls   int64
		expectErr     error
		expectRowIds  []string
		expectNoError bool
	}{
		{
			name:          "failedPrecondition once, then the message loads",
			failures:      1,
			errorBody:     errorFailedPrecondition,
			expectCalls:   2,
			expectRowIds:  []string{idOK1},
			expectNoError: true,
		},
		{
			name:          "failedPrecondition on every retry but the last, then the message loads",
			failures:      getMessageAttempts - 1,
			errorBody:     errorFailedPrecondition,
			expectCalls:   getMessageAttempts,
			expectRowIds:  []string{idOK1},
			expectNoError: true,
		},
		{
			name:        "failedPrecondition on every retry fails the message",
			failures:    getMessageAttempts,
			errorBody:   errorFailedPrecondition,
			expectCalls: getMessageAttempts,
			expectErr:   common.ErrCaller,
		},
		{
			name:        "other 400 is not retried",
			failures:    1,
			errorBody:   errorInvalidArgument,
			expectCalls: 1,
			expectErr:   common.ErrCaller,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int64

			srv := mockserver.NewServer(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				if calls.Add(1) <= tt.failures {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write(tt.errorBody)

					return
				}

				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(responseMessageOK1)
			})
			t.Cleanup(srv.Close)

			conn, err := constructTestAdapter(srv)
			if err != nil {
				t.Fatalf("failed to construct test connector: %v", err)
			}

			batchRes, err := conn.GetRecordsByIds(t.Context(), "messages", []string{idOK1}, nil, nil)

			if got := calls.Load(); got != tt.expectCalls {
				t.Fatalf("expected %d requests, got %d", tt.expectCalls, got)
			}

			if tt.expectNoError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.expectErr != nil && !errors.Is(err, tt.expectErr) {
				t.Fatalf("expected error %v in chain, got %v", tt.expectErr, err)
			}

			if tt.expectRowIds == nil {
				return
			}

			if batchRes == nil || len(batchRes.Rows) != len(tt.expectRowIds) {
				t.Fatalf("expected rows %v, got %+v", tt.expectRowIds, batchRes)
			}

			for i, want := range tt.expectRowIds {
				if batchRes.Rows[i].Id != want {
					t.Fatalf("row %d: expected id %q, got %q", i, want, batchRes.Rows[i].Id)
				}
			}
		})
	}
}
