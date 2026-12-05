// Package pagedbatch walks several paginated collections at once, such as the custom fields of every
// job on a page. The first page of every collection goes out as one request batch
// (JSONHTTPClient.DoBatch), then the next page of every collection that has one, and so on. The
// walk keeps the batch's concurrency limit, its stop on a 429, and the reuse of saved responses when
// the read is tried again.
//
// A connector supplies the request for each collection's first page (its seed), a StepFunc that
// reads one page, and the item type. Run collects the items of every collection.
package pagedbatch

import (
	"context"
	"fmt"
	"net/http"

	"github.com/amp-labs/connectors/common"
)

// StepFunc reads one page of the collection that starts at seeds[seedIndex]. It returns the page's
// items and the request for the collection's next page. A next request with no URL ends the
// collection. The response's Request is the request that fetched this page, and its Err is that
// request's own error, such as a 404: StepFunc decides whether it ends the collection or, by
// returning an error, the whole walk.
type StepFunc[T any] func(seedIndex int, rsp common.BatchResponse) (items []T, next common.BatchRequest, err error)

// TooManyPagesError is the error Run returns when a collection still has a next page after the
// number of pages set with WithMaxPages.
type TooManyPagesError struct {
	// SeedIndex is the index in seeds of the collection that has too many pages.
	SeedIndex int

	// MaxPages is the limit the collection reached.
	MaxPages int
}

func (e *TooManyPagesError) Error() string {
	return fmt.Sprintf("pagedbatch: collection %d has more than %d pages", e.SeedIndex, e.MaxPages)
}

// Option configures Run.
type Option func(*options)

type options struct {
	maxPages     int
	batchOptions []common.BatchOption
}

// WithMaxPages stops the walk with a *TooManyPagesError when a collection has read n pages and still
// has a next one. Without it, a collection is read until its StepFunc ends it.
func WithMaxPages(n int) Option {
	return func(o *options) {
		o.maxPages = n
	}
}

// WithBatchOptions passes opts to every DoBatch call of the walk.
func WithBatchOptions(opts ...common.BatchOption) Option {
	return func(o *options) {
		o.batchOptions = append(o.batchOptions, opts...)
	}
}

// Run sends seeds, the first page of every collection, as a batch, passes every response to step in
// order, and sends the next requests step returns as the following batch, until no collection has a
// next page. It returns the items of every collection, indexed like seeds, in page order. It stops
// at the first error from a batch or from step.
func Run[T any](
	ctx context.Context,
	client *common.JSONHTTPClient,
	seeds []common.BatchRequest,
	step StepFunc[T],
	opts ...Option,
) ([][]T, error) {
	var options options
	for _, opt := range opts {
		opt(&options)
	}

	collected := make([][]T, len(seeds))
	pagesRead := make([]int, len(seeds))

	pending := seeds

	// pendingSeeds[i] is the index in seeds of the collection that pending[i] belongs to.
	pendingSeeds := make([]int, len(seeds))
	for i := range pendingSeeds {
		pendingSeeds[i] = i
	}

	for len(pending) > 0 {
		responses, err := client.DoBatch(ctx, pending, options.batchOptions...)
		if err != nil {
			return nil, err
		}

		nextRequests := make([]common.BatchRequest, 0, len(pending))
		nextSeeds := make([]int, 0, len(pending))

		for i, rsp := range responses {
			seedIndex := pendingSeeds[i]

			items, next, err := step(seedIndex, rsp)
			if err != nil {
				return nil, err
			}

			collected[seedIndex] = append(collected[seedIndex], items...)
			pagesRead[seedIndex]++

			if next.URL == "" {
				continue
			}

			if options.maxPages > 0 && pagesRead[seedIndex] >= options.maxPages {
				return nil, &TooManyPagesError{SeedIndex: seedIndex, MaxPages: options.maxPages}
			}

			nextRequests = append(nextRequests, next)
			nextSeeds = append(nextSeeds, seedIndex)
		}

		pending, pendingSeeds = nextRequests, nextSeeds
	}

	return collected, nil
}

// Get returns a GET request for url.
func Get(url string) common.BatchRequest {
	return common.BatchRequest{Method: http.MethodGet, URL: url}
}
