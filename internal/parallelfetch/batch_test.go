package parallelfetch

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

type jsonBatchClientFunc func(
	context.Context,
	[]common.BatchRequest,
	...common.BatchOption,
) ([]common.BatchResponse, error)

type batchTestRecord struct {
	Name string `json:"name"`
}

func (f jsonBatchClientFunc) DoBatch(
	ctx context.Context,
	reqs []common.BatchRequest,
	opts ...common.BatchOption,
) ([]common.BatchResponse, error) {
	return f(ctx, reqs, opts...)
}

func TestExecuteBatch(t *testing.T) {
	t.Parallel()

	requestErr := errors.New("request failed")
	decodeErr := errors.New("decode failed")
	response := newBatchTestResponse(t, `{"name":"Alice"}`)
	expectedRequestURLs := []string{
		"https://example.com/first",
		"https://example.com/second",
		"https://example.com/third",
	}
	var receivedRequests []common.BatchRequest
	var calledTask1, calledTask2, calledTask3 bool
	requestCountErr := errors.New("unexpected request count")

	client := jsonBatchClientFunc(func(
		_ context.Context,
		requests []common.BatchRequest,
		_ ...common.BatchOption,
	) ([]common.BatchResponse, error) {
		if len(requests) != 3 {
			return nil, requestCountErr
		}
		receivedRequests = append([]common.BatchRequest(nil), requests...)

		return []common.BatchResponse{
			{Request: requests[0], Response: response},
			{Request: requests[1], Err: requestErr},
			{Request: requests[2], Response: response},
		}, nil
	})

	tasks := []BatchTask[string, batchTestRecord]{
		{
			ID:      "id1",
			Request: common.BatchRequest{Method: http.MethodGet, URL: "https://example.com/first"},
			Decode: func(response *common.JSONHTTPResponse) (batchTestRecord, error) {
				calledTask1 = true
				data, err := common.UnmarshalJSON[batchTestRecord](response)
				if err != nil {
					return batchTestRecord{}, err
				}

				return *data, nil
			},
		}, {
			ID:      "id2",
			Request: common.BatchRequest{Method: http.MethodGet, URL: "https://example.com/second"},
			Decode: func(*common.JSONHTTPResponse) (batchTestRecord, error) {
				// This decoder won't be even invoked because `requestErr` is returned prior to decode.
				calledTask2 = true

				return batchTestRecord{}, nil
			},
		}, {
			ID:      "id3",
			Request: common.BatchRequest{Method: http.MethodGet, URL: "https://example.com/third"},
			Decode: func(*common.JSONHTTPResponse) (batchTestRecord, error) {
				calledTask3 = true

				return batchTestRecord{}, decodeErr
			},
		},
	}

	result, gotBatchErr := ExecuteBatch(context.Background(), client, tasks)

	comparison := testutils.NewCompareResult()
	defer comparison.Validate(t, "TestExecuteBatch")

	requestURLs := make([]string, len(receivedRequests))
	for index, request := range receivedRequests {
		requestURLs[index] = request.URL
	}

	// Verify the batch invocation and its overall outcome.
	comparison.Assert("request URLs", expectedRequestURLs, requestURLs)
	comparison.AssertErr("batch error", nil, gotBatchErr)

	// Verify each task's id1 or failure was collected under its ID.
	comparison.Assert("record count", 1, len(result.Records))
	comparison.Assert("error count", 2, len(result.Errors))
	comparison.Assert("id1: record", batchTestRecord{Name: "Alice"}, result.Records["id1"])
	comparison.AssertErr("id2: error", requestErr, result.Errors["id2"])
	comparison.AssertErr("id3: error", decodeErr, result.Errors["id3"])
	comparison.Assert("id1: was called", true, calledTask1)
	comparison.Assert("id2: was called", false, calledTask2)
	comparison.Assert("id3: was called", true, calledTask3)
}

func newBatchTestResponse(t *testing.T, body string) *common.JSONHTTPResponse {
	t.Helper()

	response, err := common.ParseJSONResponse(
		context.Background(),
		&http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
		},
		[]byte(body),
	)
	if err != nil {
		t.Fatalf("failed to create JSON response: %v", err)
	}

	return response
}
