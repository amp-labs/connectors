// nolint:revive,godoclint
package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFailureReasonOf_Nil(t *testing.T) {
	t.Parallel()

	if got := FailureReasonOf(nil); got != FailureReasonUnknown {
		t.Errorf("FailureReasonOf(nil) = %q, want %q", got, FailureReasonUnknown)
	}
}

func TestFailureReasonOf_NotFound(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
	}{
		{"sentinel", ErrNotFound},
		{"wrapped sentinel", fmt.Errorf("fetch job-1: %w", ErrNotFound)},
		{"http 404", NewHTTPError(http.StatusNotFound, nil, nil, ErrNotFound)},
		{"http 404 joined with context", errors.Join(
			errors.New("fetch job-1"), //nolint:err113
			NewHTTPError(http.StatusNotFound, nil, nil, ErrNotFound),
		)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := FailureReasonOf(tc.err); got != FailureReasonNotFound {
				t.Errorf("FailureReasonOf(%v) = %q, want %q", tc.err, got, FailureReasonNotFound)
			}
		})
	}
}

// A 404 is classified not-found even when its ErrorClass says otherwise.
func TestFailureReasonOf_NotFoundBeatsErrorClass(t *testing.T) {
	t.Parallel()

	err := NewHTTPError(http.StatusNotFound, nil, nil, ErrBadRequest)

	if ClassOf(err) != ErrorClassBadRequest {
		t.Fatalf("precondition: ClassOf = %q, want %q", ClassOf(err), ErrorClassBadRequest)
	}

	if got := FailureReasonOf(err); got != FailureReasonNotFound {
		t.Errorf("FailureReasonOf(%v) = %q, want %q", err, got, FailureReasonNotFound)
	}
}

func TestFailureReasonOf_ByErrorClass(t *testing.T) {
	t.Parallel()

	cases := []struct {
		err  error
		want FailureReason
	}{
		{ErrLimitExceeded, FailureReasonRateLimited},
		{NewHTTPError(http.StatusTooManyRequests, nil, nil, ErrRetryable), FailureReasonRateLimited},
		{ErrServer, FailureReasonTransient},
		{ErrRetryable, FailureReasonTransient},
		{ErrAccessToken, FailureReasonPermanent},
		{ErrInvalidGrant, FailureReasonPermanent},
		{ErrForbidden, FailureReasonPermanent},
		{ErrApiDisabled, FailureReasonPermanent},
		{ErrBadRequest, FailureReasonPermanent},
		{ErrCursorGone, FailureReasonPermanent},
		{errors.New("something nobody classified"), FailureReasonUnknown}, //nolint:err113
	}

	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			t.Parallel()

			if got := FailureReasonOf(tc.err); got != tc.want {
				t.Errorf("FailureReasonOf(%v) = %q, want %q", tc.err, got, tc.want)
			}
		})
	}
}

func TestNewRecordFailure(t *testing.T) {
	t.Parallel()

	cause := fmt.Errorf("fetch contact-9: %w", ErrNotFound)

	failure := NewRecordFailure("contact-9", cause)

	if failure.RecordId != "contact-9" {
		t.Errorf("RecordId = %q, want %q", failure.RecordId, "contact-9")
	}

	if !errors.Is(failure.Err, ErrNotFound) {
		t.Errorf("Err = %v, want it to wrap ErrNotFound", failure.Err)
	}

	if failure.Reason != FailureReasonNotFound {
		t.Errorf("Reason = %q, want %q", failure.Reason, FailureReasonNotFound)
	}
}

func TestBatchReadResult_AddFailure(t *testing.T) {
	t.Parallel()

	result := NewBatchReadResult([]ReadResultRow{{Id: "1"}})

	if result.HasFailures() {
		t.Error("a fresh result built from rows must have no failures")
	}

	result.AddFailure("2", ErrLimitExceeded)

	if !result.HasFailures() {
		t.Fatal("HasFailures() = false after AddFailure")
	}

	if len(result.Failures) != 1 {
		t.Fatalf("len(Failures) = %d, want 1", len(result.Failures))
	}

	if result.Failures[0].Reason != FailureReasonRateLimited {
		t.Errorf("Reason = %q, want %q", result.Failures[0].Reason, FailureReasonRateLimited)
	}

	if len(result.Rows) != 1 {
		t.Errorf("len(Rows) = %d, want 1", len(result.Rows))
	}
}

// HasFailures handles a nil result.
func TestBatchReadResult_HasFailuresNil(t *testing.T) {
	t.Parallel()

	var result *BatchReadResult

	if result.HasFailures() {
		t.Error("nil result must report no failures")
	}
}

// Every error becomes a failure in request order with its reason; the errors that are not
// not-found are also returned, joined in request order and naming their ids.
func TestBatchReadResult_ReportFetchErrors(t *testing.T) {
	t.Parallel()

	ids := []string{"a", "b", "c", "d", "e"}
	serverErr := NewHTTPError(http.StatusInternalServerError, nil, nil, ErrServer)

	result := NewBatchReadResult(nil)

	err := result.ReportFetchErrors(ids, map[int]error{
		4: NewHTTPError(http.StatusNotFound, nil, nil, ErrRetryable),
		3: ErrLimitExceeded,
		1: fmt.Errorf("wrapped: %w", ErrNotFound),
		0: serverErr,
	})

	got := make([]string, 0, len(result.Failures))
	for _, failure := range result.Failures {
		got = append(got, failure.RecordId+":"+string(failure.Reason))
	}

	want := []string{"a:transient", "b:not_found", "d:rate_limited", "e:not_found"}
	if !slices.Equal(got, want) {
		t.Errorf("failures %v, want %v", got, want)
	}

	if !errors.Is(err, ErrServer) || !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("error %v must wrap every non-not-found error", err)
	}

	if errors.Is(err, ErrNotFound) {
		t.Errorf("error %v must not include the not-found errors", err)
	}

	if want := "record a: " + serverErr.Error() + "\nrecord d: " + ErrLimitExceeded.Error(); err.Error() != want {
		t.Errorf("error %q, want %q", err.Error(), want)
	}
}

// No errors, or only not-found errors, return no error.
func TestBatchReadResult_ReportFetchErrorsNoError(t *testing.T) {
	t.Parallel()

	result := NewBatchReadResult(nil)

	if err := result.ReportFetchErrors([]string{"a"}, nil); err != nil {
		t.Errorf("no errors: got %v", err)
	}

	if err := result.ReportFetchErrors([]string{"a"}, map[int]error{0: ErrNotFound}); err != nil {
		t.Errorf("only not-found: got %v", err)
	}

	if len(result.Failures) != 1 {
		t.Errorf("expected one not-found failure, got %d", len(result.Failures))
	}
}

func TestBatchReadResult_ReportMissingIds(t *testing.T) {
	t.Parallel()

	t.Run("absent ids are reported as not found", func(t *testing.T) {
		t.Parallel()

		records := []map[string]any{
			{"id": "a", "name": "Anna"},
			{"id": "c", "name": "Cleo"},
		}

		result := marshalForBatch(t, records, []string{"name"})
		result.ReportMissingIds([]string{"a", "b", "c", "d"})

		if len(result.Rows) != 2 {
			t.Fatalf("expected 2 rows, got %d", len(result.Rows))
		}

		got := make([]string, 0, len(result.Failures))
		for _, failure := range result.Failures {
			if failure.Reason != FailureReasonNotFound {
				t.Errorf("failure for %q: reason %q, want %q", failure.RecordId, failure.Reason, FailureReasonNotFound)
			}

			got = append(got, failure.RecordId)
		}

		if !slices.Equal(got, []string{"b", "d"}) {
			t.Errorf("failures %v, want [b d] in requested order", got)
		}
	})

	// A numeric id in the response matches the requested string id.
	t.Run("numeric record ids match the requested strings", func(t *testing.T) {
		t.Parallel()

		records := []map[string]any{{"id": float64(1234), "name": "Numeric"}}

		result := marshalForBatch(t, records, nil)
		result.ReportMissingIds([]string{"1234"})

		if result.HasFailures() {
			t.Fatalf("expected no failures, got %+v", result.Failures)
		}
	})

	t.Run("a repeated missing id is reported once", func(t *testing.T) {
		t.Parallel()

		result := marshalForBatch(t, nil, nil)
		result.ReportMissingIds([]string{"x", "x"})

		if len(result.Failures) != 1 {
			t.Fatalf("expected 1 failure, got %d", len(result.Failures))
		}
	})

	t.Run("everything returned means no failures", func(t *testing.T) {
		t.Parallel()

		records := []map[string]any{{"id": "a"}, {"id": "b"}}

		result := marshalForBatch(t, records, nil)
		result.ReportMissingIds([]string{"a", "b"})

		if result.HasFailures() {
			t.Fatalf("expected no failures, got %+v", result.Failures)
		}
	})
}

// marshalForBatch builds a BatchReadResult from raw records with GetMarshaledData.
func marshalForBatch(t *testing.T, records []map[string]any, fields []string) *BatchReadResult {
	t.Helper()

	rows, err := GetMarshaledData(records, fields)
	if err != nil {
		t.Fatal(err)
	}

	return NewBatchReadResult(rows)
}

func TestBatchReadResult_MarshalJSON(t *testing.T) {
	t.Parallel()

	httpErr := NewHTTPError(
		http.StatusUnauthorized,
		[]byte(`{"message":"unauthorized"}`),
		Headers{{Key: "Set-Cookie", Value: "session=secret"}},
		ErrAccessToken,
	)

	type output struct {
		json string
		err  error
	}

	cases := []struct {
		name string
		in   BatchReadResult
		want output
	}{
		{
			name: "no batch error leaves the error key out",
			in:   BatchReadResult{Rows: []ReadResultRow{}},
			want: output{json: `{"rows":[]}`},
		},
		{
			name: "HTTP error is written as its text, without the response headers",
			in: BatchReadResult{
				Rows: []ReadResultRow{},
				Error: &BatchReadError{
					ErrorType: "INVALID_CREDENTIAL",
					Message:   "credentials marked as invalid",
					RawError:  httpErr,
				},
			},
			want: output{json: `{"rows":[],"error":{"errorType":"INVALID_CREDENTIAL",` +
				`"message":"credentials marked as invalid","rawError":"HTTP status 401: access token invalid"}}`},
		},
		{
			name: "wrapped error is written as its text",
			in: BatchReadResult{
				Rows: []ReadResultRow{},
				Error: &BatchReadError{
					ErrorType: "RATE_LIMITED",
					Message:   "the provider rate-limited the request",
					RawError:  fmt.Errorf("fetch contacts: %w", ErrLimitExceeded),
				},
			},
			want: output{json: `{"rows":[],"error":{"errorType":"RATE_LIMITED",` +
				`"message":"the provider rate-limited the request","rawError":"fetch contacts: ` +
				ErrLimitExceeded.Error() + `"}}`},
		},
		{
			name: "nil raw error is written as an empty string",
			in: BatchReadResult{
				Rows:  []ReadResultRow{},
				Error: &BatchReadError{ErrorType: "PROVIDER_ERROR", Message: "the provider returned an error"},
			},
			want: output{json: `{"rows":[],"error":{"errorType":"PROVIDER_ERROR",` +
				`"message":"the provider returned an error","rawError":""}}`},
		},
	}

	var wg sync.WaitGroup

	// Serialize each case and compare the whole JSON document.
	for _, tc := range cases {
		wg.Go(func() {
			body, err := json.Marshal(tc.in)
			assert.Equal(t, tc.want, output{json: string(body), err: err}, tc.name)
		})
	}

	wg.Wait()
}
