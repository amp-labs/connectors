package searchhelper

import (
	"testing"

	"github.com/amp-labs/connectors/common"
)

func TestPageSizeUpTo(t *testing.T) {
	t.Parallel()

	for requested, want := range map[int64]int64{0: 100, -1: 100, 10: 10, 100: 100, 500: 100} {
		if got := PageSizeUpTo(&common.SearchParams{Limit: requested}, 100); got != want {
			t.Errorf("PageSizeUpTo(%d, 100) = %d, want %d", requested, got, want)
		}
	}
}
