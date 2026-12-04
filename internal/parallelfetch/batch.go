package parallelfetch

import (
	"context"
	"errors"
	"fmt"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
)

// BatchDecoder converts a successful JSON batch response into the task's typed data.
type BatchDecoder[DATA any] func(*common.JSONHTTPResponse) (DATA, error)

// BatchTask describes one request that should be executed by JSONHTTPClient.DoBatch.
// Decode converts that request's successful JSON response into its typed task data.
type BatchTask[ID comparable, DATA any] struct {
	ID      ID
	Request common.BatchRequest
	Decode  BatchDecoder[DATA]
}

// JsonBatchClient is implemented by common.JSONHTTPClient and allows ExecuteBatch to be tested
// independently of HTTP transport setup.
type JsonBatchClient interface {
	DoBatch(
		ctx context.Context,
		reqs []common.BatchRequest,
		opts ...common.BatchOption,
	) ([]common.BatchResponse, error)
}

// ExecuteBatch sends all task requests with JSONHTTPClient.DoBatch and collects decoded results.
// Individual request or decode failures are stored in Result.Errors. A batch-level error is
// returned unchanged so callers can handle retryable batch failures.
func ExecuteBatch[ID comparable, DATA any]( // nolint:cyclop,funlen
	ctx context.Context,
	client JsonBatchClient,
	tasks []BatchTask[ID, DATA],
	opts ...common.BatchOption,
) (Result[ID, DATA], error) {
	result := Result[ID, DATA]{
		Records: make(datautils.Map[ID, DATA]),
		Errors:  make(datautils.Map[ID, error]),
	}

	if len(tasks) == 0 {
		return result, nil
	}

	if client == nil {
		return result, fmt.Errorf("%w: JSON batch client is nil", errors.Join(common.ErrInvalidImplementation))
	}

	// Validate all tasks have a decoder and collect requests for DoBatch.
	requests := make([]common.BatchRequest, 0, len(tasks))
	for _, task := range tasks {
		if task.Decode == nil {
			return result, fmt.Errorf("%w: batch task response decoder is nil", common.ErrInvalidImplementation)
		}

		requests = append(requests, task.Request)
	}

	if len(requests) == 0 {
		return result, nil
	}

	responses, err := client.DoBatch(ctx, requests, opts...)
	if err != nil {
		return result, err
	}

	if len(responses) != len(tasks) {
		return result, fmt.Errorf(
			"%w: DoBatch returned %v responses while expected %v",
			common.ErrInvalidImplementation, len(responses), len(tasks),
		)
	}

	for index, task := range tasks {
		response := responses[index]
		if response.Err != nil {
			result.Errors[task.ID] = response.Err

			continue
		}

		if response.Response == nil {
			result.Errors[task.ID] = fmt.Errorf("%w: batch response has no JSON response", common.ErrInvalidImplementation)

			continue
		}

		data, err := task.Decode(response.Response)
		if err != nil {
			result.Errors[task.ID] = err

			continue
		}

		result.Records[task.ID] = data
	}

	return result, nil
}
