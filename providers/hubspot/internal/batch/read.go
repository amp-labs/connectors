package batch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/amp-labs/connectors/common"
)

// categoryObjectNotFound is the error category HubSpot reports for batch read inputs that do not
// exist, such as records deleted since their identifiers were collected.
const categoryObjectNotFound = "OBJECT_NOT_FOUND"

// ObjectNotFoundError is an API-reported soft error for batch read inputs that do not exist.
// Callers that can do without those records use errors.As to tell it apart from other errors.
type ObjectNotFoundError struct {
	Message string
}

// Error returns the message HubSpot reported.
func (e *ObjectNotFoundError) Error() string {
	return e.Message
}

// ReadParams describes a batch read request.
//
// ObjectName identifies the HubSpot object type to read, and Identifiers contains the object IDs to fetch.
type ReadParams struct {
	ObjectName  common.ObjectName
	Identifiers []string
}

// ReadResult contains the records and errors returned from a batch read.
//
// Records includes all successfully decoded results returned by the API into type [B].
// Errors includes transport, decoding and request batch errors, and API-reported soft errors.
type ReadResult[B any] struct {
	Records []B
	Errors  []error
}

// Read performs a batch read for the requested object type and identifiers.
//
// HubSpot batch read endpoints require identifiers to be sent in chunks, so
// this function splits the request into payloads of the supported size and
// sends them as a DoBatch request batch, which bounds the requests in flight
// and stops at a 429. Successful results are collected into Records,
// while any transport, decoding, or API soft errors are collected into Errors.
func Read[B any](ctx context.Context, adapter *Adapter, params ReadParams) *ReadResult[B] {
	numRecords := len(params.Identifiers)
	result := &ReadResult[B]{
		Records: make([]B, 0, numRecords),
		Errors:  make([]error, 0),
	}

	payloadList := newPayloadChunks(params.Identifiers)
	if len(payloadList) == 0 {
		return result
	}

	requests, err := newReadRequests(adapter, params.ObjectName, payloadList)
	if err != nil {
		result.Errors = append(result.Errors, err)

		return result
	}

	responses, err := adapter.Client.DoBatch(ctx, requests)
	if err != nil {
		result.Errors = append(result.Errors, err)

		return result
	}

	for _, response := range responses {
		if response.Err != nil {
			result.Errors = append(result.Errors, response.Err)

			continue
		}

		// Parse the response to obtain any API errors.
		apiResponse, err := common.UnmarshalJSON[readResponse[B]](response.Response)
		if err != nil {
			result.Errors = append(result.Errors, err)

			continue
		}

		result.Errors = append(result.Errors, apiResponse.softErrors()...)
		result.Records = append(result.Records, apiResponse.Results...)
	}

	return result
}

// newReadRequests builds one batch read request per payload.
func newReadRequests(
	adapter *Adapter, objectName common.ObjectName, payloadList []*readPayload,
) ([]common.BatchRequest, error) {
	url, err := adapter.getReadURL(objectName)
	if err != nil {
		return nil, err
	}

	requests := make([]common.BatchRequest, len(payloadList))

	for index, payload := range payloadList {
		body, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}

		requests[index] = common.BatchRequest{Method: http.MethodPost, URL: url.String(), Body: body}
	}

	return requests, nil
}

type readPayload struct {
	Inputs []readPayloadInput `json:"inputs"`
}

type readPayloadInput struct {
	ID string `json:"id"`
}

// newPayloadChunks splits identifiers into request-sized payloads.
//
// HubSpot batch read endpoints accept a limited number of identifiers per
// request, so this helper chunks the input into batches of that size.
func newPayloadChunks(identifiers []string) []*readPayload {
	// https://developers.hubspot.com/docs/api-reference/latest/marketing/campaigns/batch/get-campaigns
	const maxBatchSize = 50

	if len(identifiers) == 0 {
		return nil
	}

	iterator := slices.Chunk(identifiers, maxBatchSize)

	var batches []*readPayload
	iterator(func(ids []string) bool {
		inputs := make([]readPayloadInput, len(ids))
		for index, id := range ids {
			inputs[index] = readPayloadInput{ID: id}
		}

		batches = append(batches, &readPayload{Inputs: inputs})

		return true // continue iteration
	})

	return batches
}

// readResponse mirrors the HubSpot batch read response.
//
// Results contains successfully decoded records of type [B],
// and Errors contains API errors reported for individual inputs.
type readResponse[B any] struct {
	CompletedAt time.Time `json:"completedAt"`
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"startedAt"`
	Results     []B       `json:"results"`
	Errors      []struct {
		Status      string `json:"status"`
		Category    string `json:"category"`
		SubCategory string `json:"subCategory"`
		Message     string `json:"message"`
		Context     any    `json:"context"`
	} `json:"errors"`
	NumErrors int `json:"numErrors"`
}

// softErrors returns the errors HubSpot reported for individual inputs. Inputs that do not exist
// are reported as ObjectNotFoundError.
func (r readResponse[B]) softErrors() []error {
	softErrors := make([]error, 0, len(r.Errors))

	for _, errorObject := range r.Errors {
		if errorObject.Category == categoryObjectNotFound {
			softErrors = append(softErrors, &ObjectNotFoundError{Message: errorObject.Message})

			continue
		}

		softErrors = append(softErrors, errors.New(errorObject.Message)) // nolint:err113
	}

	return softErrors
}
