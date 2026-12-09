package readhelper

import (
	"strconv"

	"github.com/amp-labs/connectors/common"
)

// PageSizeWithDefaultStr returns the user-specified page size from params,
// converted to a string. If params.PageSize is empty value, defaultPageSize is returned instead.
func PageSizeWithDefaultStr(params common.ReadParams, defaultPageSize string) string {
	if params.PageSize <= 0 {
		return defaultPageSize
	}

	return strconv.Itoa(params.PageSize)
}

// PageSizeWithDefault returns the user-specified page size from params.
// If params.PageSize is empty value, defaultPageSize is returned instead.
func PageSizeWithDefault(params common.ReadParams, defaultPageSize int) int {
	if params.PageSize <= 0 {
		return defaultPageSize
	}

	return params.PageSize
}

// PageSizeUpTo returns the user-specified page size from params.
// If params.PageSize is empty or above maxPageSize, maxPageSize is returned instead.
func PageSizeUpTo(params common.ReadParams, maxPageSize int) int {
	if params.PageSize <= 0 || params.PageSize > maxPageSize {
		return maxPageSize
	}

	return params.PageSize
}
