package readhelper

import (
	"testing"

	"github.com/amp-labs/connectors/common"
)

func TestPageSizeUpTo(t *testing.T) {
	t.Parallel()

	for requested, want := range map[int]int{0: 100, -1: 100, 10: 10, 100: 100, 500: 100} {
		if got := PageSizeUpTo(common.ReadParams{PageSize: requested}, 100); got != want {
			t.Errorf("PageSizeUpTo(%d, 100) = %d, want %d", requested, got, want)
		}
	}
}
