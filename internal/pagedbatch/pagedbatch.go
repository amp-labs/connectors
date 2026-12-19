// Package pagedbatch walks several paginated collections at once, such as the custom fields of every
// job on a page. The first page of every collection goes out as one request batch
// (JSONHTTPClient.DoBatch), then the next page of every collection that has one, and so on. The
// walk keeps the batch's concurrency limit, its stop on a 429, and the reuse of saved responses when
// the read is tried again.
//
// A connector supplies the request for each collection's first page, a StepFunc that reads one
// page, and the item type. Run collects the items of every collection.
package pagedbatch

import (
	"context"
	"fmt"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/parallelfetch"
)

// StepFunc reads one page of the collection that starts at requests[index]. It returns the page's
// items and the request for the collection's next page. A next request with no URL ends the
// collection. The response's Request is the request that fetched this page, and its Err is that
// request's own error, such as a 404: StepFunc decides whether it ends the collection or, by
// returning an error, the whole walk.
type StepFunc[T any] func(index int, rsp common.BatchResponse) (items []T, next common.BatchRequest, err error)

// TooManyPagesError is the error Run returns when a collection still has a next page after the
// number of pages set with WithMaxPages.
type TooManyPagesError struct {
	// Index is the index in requests of the collection that has too many pages.
	Index int

	// MaxPages is the limit the collection reached.
	MaxPages int
}

func (e *TooManyPagesError) Error() string {
	return fmt.Sprintf("pagedbatch: collection %d has more than %d pages", e.Index, e.MaxPages)
}

// Option configures Run.
type Option func(*runOptions)

type runOptions struct {
	maxPages     int
	batchOptions []common.BatchOption
}

// WithMaxPages stops the walk with a *TooManyPagesError when a collection has read n pages and still
// has a next one. Without it, a collection is read until its StepFunc ends it.
func WithMaxPages(n int) Option {
	return func(o *runOptions) {
		o.maxPages = n
	}
}

// WithBatchOptions passes opts to every DoBatch call of the walk.
func WithBatchOptions(opts ...common.BatchOption) Option {
	return func(o *runOptions) {
		o.batchOptions = append(o.batchOptions, opts...)
	}
}

// Run sends requests, the first page of every collection, as a batch, passes every response to step
// in order, and sends the next requests step returns as the following batch, until no collection has
// a next page. It returns the items of every collection, indexed like requests, in page order. It
// stops at the first error from a batch or from step.
func Run[T any](
	ctx context.Context,
	client parallelfetch.JsonBatchClient,
	requests []common.BatchRequest,
	step StepFunc[T],
	opts ...Option,
) ([][]T, error) {
	var options runOptions
	for _, opt := range opts {
		opt(&options)
	}

	collected := make([][]T, len(requests))
	pagesRead := make([]int, len(requests))

	pending := requests

	// indexes[i] is the index in requests of the collection that pending[i] belongs to.
	indexes := make([]int, len(requests))
	for i := range indexes {
		indexes[i] = i
	}

	for len(pending) > 0 {
		responses, err := client.DoBatch(ctx, pending, options.batchOptions...)
		if err != nil {
			return nil, err
		}

		nextRequests := make([]common.BatchRequest, 0, len(pending))
		nextIndexes := make([]int, 0, len(pending))

		for i, rsp := range responses {
			index := indexes[i]

			items, next, err := step(index, rsp)
			if err != nil {
				return nil, err
			}

			collected[index] = append(collected[index], items...)
			pagesRead[index]++

			if next.URL == "" {
				continue
			}

			if options.maxPages > 0 && pagesRead[index] >= options.maxPages {
				return nil, &TooManyPagesError{Index: index, MaxPages: options.maxPages}
			}

			nextRequests = append(nextRequests, next)
			nextIndexes = append(nextIndexes, index)
		}

		pending, indexes = nextRequests, nextIndexes
	}

	return collected, nil
}

// Get returns a GET request for url.
func Get(url string) common.BatchRequest {
	return common.BatchRequest{Method: http.MethodGet, URL: url}
}
