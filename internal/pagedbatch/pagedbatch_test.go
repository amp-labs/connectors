package pagedbatch

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errStop = errors.New("stop")

// pagesServer serves /c/{collection}?page=N; collection c has c+1 pages.
func pagesServer(t *testing.T) (*common.JSONHTTPClient, string, func() []string) {
	t.Helper()

	var (
		mutex    sync.Mutex
		requests []string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests = append(requests, r.URL.RequestURI())
		mutex.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"page":%q}`, r.URL.Query().Get("page"))
	}))
	t.Cleanup(server.Close)

	authClient, err := common.NewHeaderAuthHTTPClient(t.Context(), common.WithHeaderClient(server.Client()))
	require.NoError(t, err)

	client := &common.JSONHTTPClient{HTTPClient: &common.HTTPClient{Client: authClient}}

	return client, server.URL, func() []string {
		mutex.Lock()
		defer mutex.Unlock()

		return append([]string(nil), requests...)
	}
}

// pageStep reads the page number from a pagesServer response. Collection c ends after page c.
func pageStep(t *testing.T, base string) StepFunc[string] {
	t.Helper()

	return func(seedIndex int, rsp common.BatchResponse) ([]string, common.BatchRequest, error) {
		require.NoError(t, rsp.Err)

		body, _ := rsp.Response.Body()
		page, err := body.GetKey("page")
		require.NoError(t, err)

		current, err := strconv.Atoi(page.MustString())
		require.NoError(t, err)

		if current >= seedIndex {
			return []string{page.MustString()}, common.BatchRequest{}, nil
		}

		return []string{page.MustString()}, Get(fmt.Sprintf("%s/c/%d?page=%d", base, seedIndex, current+1)), nil
	}
}

func TestRunWalksEveryCollectionToItsEnd(t *testing.T) {
	t.Parallel()

	client, base, requests := pagesServer(t)

	seeds := []common.BatchRequest{Get(base + "/c/0?page=0"), Get(base + "/c/1?page=0"), Get(base + "/c/2?page=0")}

	collected, err := Run(t.Context(), client, seeds, pageStep(t, base),
		WithBatchOptions(common.WithBatchConcurrency(1)))
	require.NoError(t, err)

	assert.Equal(t, [][]string{{"0"}, {"0", "1"}, {"0", "1", "2"}}, collected)
	assert.Equal(t, []string{
		"/c/0?page=0", "/c/1?page=0", "/c/2?page=0", // first round
		"/c/1?page=1", "/c/2?page=1", // second round
		"/c/2?page=2", // third round
	}, requests(), "every round is one batch, in collection order")
}

func TestRunStopsAtTheFirstError(t *testing.T) {
	t.Parallel()

	client, base, requests := pagesServer(t)

	seeds := []common.BatchRequest{Get(base + "/c/0?page=0"), Get(base + "/c/1?page=0")}

	collected, err := Run(t.Context(), client, seeds,
		func(seedIndex int, _ common.BatchResponse) ([]string, common.BatchRequest, error) {
			if seedIndex == 0 {
				return nil, common.BatchRequest{}, errStop
			}

			return []string{"item"}, Get(base + "/c/1?page=1"), nil
		})
	require.ErrorIs(t, err, errStop)
	assert.Nil(t, collected)
	assert.Len(t, requests(), 2, "no next round after an error")
}

func TestRunStopsACollectionPastMaxPages(t *testing.T) {
	t.Parallel()

	client, base, requests := pagesServer(t)

	// Collection 2 has three pages; a limit of two stops it after its second page.
	seeds := []common.BatchRequest{Get(base + "/c/0?page=0"), Get(base + "/c/1?page=0"), Get(base + "/c/2?page=0")}

	collected, err := Run(t.Context(), client, seeds, pageStep(t, base), WithMaxPages(2))

	tooMany, ok := errors.AsType[*TooManyPagesError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, &TooManyPagesError{SeedIndex: 2, MaxPages: 2}, tooMany)
	assert.Nil(t, collected)
	assert.Len(t, requests(), 5, "two full rounds, no third")
}
