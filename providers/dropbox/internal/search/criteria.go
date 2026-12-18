package search

import (
	"errors"
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
)

const (
	searchFieldName        = "name"
	searchFieldPathDisplay = "path_display"
	searchFieldPathLower   = "path_lower"
	searchFieldFolderPath  = "path"
)

var (
	ErrUnsupportedSearchOperator = errors.New("unsupported search operator")
	ErrUnsupportedSearchField    = errors.New("field is not supported in search filter")
	ErrInvalidSearchFilter       = errors.New("invalid search filter")
	ErrUnsupportedFilterMix      = errors.New("unsupported combination of search filters")
)

// fileSearchCriteria is the normalized eq-filter input for files search.
//
// Exactly one lookup mode is active after validation: id or filePath (exact get_metadata
// lookup, at most one result), or name plus folderPath (search_v2 under that folder).
type fileSearchCriteria struct {
	id         string
	name       string
	filePath   string
	folderPath string
}

func resolveFileSearchFilters(filter common.SearchFilter) (fileSearchCriteria, error) {
	var criteria fileSearchCriteria

	seen := make(map[string]bool, len(filter.FieldFilters))

	for _, fieldFilter := range filter.FieldFilters {
		if err := accumulateFileSearchFilter(&criteria, seen, fieldFilter); err != nil {
			return fileSearchCriteria{}, err
		}
	}

	return validateFileSearchCriteria(criteria, seen)
}

// requiredNameSearchFilter returns the file name for search_v2 flows (initial and continue).
//
// Dropbox cursors are opaque; continuation does not re-send the original query options,
// so callers must supply the same name and path filters on every page of a name search.
func requiredNameSearchFilter(params *common.SearchParams) (string, error) {
	criteria, err := resolveFileSearchFilters(params.Filter)
	if err != nil {
		return "", err
	}

	if criteria.name == "" {
		return "", fmt.Errorf(
			"%w: search_v2 requires name and path filters on every request including continuation",
			ErrInvalidSearchFilter,
		)
	}

	return criteria.name, nil
}

func accumulateFileSearchFilter(
	criteria *fileSearchCriteria, seen map[string]bool, fieldFilter common.FieldFilter,
) error {
	if fieldFilter.Operator != common.FilterOperatorEQ {
		return fmt.Errorf("%w: %q", ErrUnsupportedSearchOperator, fieldFilter.Operator)
	}

	if seen[fieldFilter.FieldName] {
		return fmt.Errorf(
			"%w: field %q appears more than once",
			ErrInvalidSearchFilter,
			fieldFilter.FieldName,
		)
	}

	seen[fieldFilter.FieldName] = true

	if fieldFilter.FieldName == searchFieldFolderPath {
		path, err := folderPathFilterValue(fieldFilter.Value)
		if err != nil {
			return fmt.Errorf("%w: field %q: %w", ErrInvalidSearchFilter, fieldFilter.FieldName, err)
		}

		criteria.folderPath = path

		return nil
	}

	value, err := common.StringFilterValue(fieldFilter.Value)
	if err != nil {
		return fmt.Errorf("%w: field %q: %w", ErrInvalidSearchFilter, fieldFilter.FieldName, err)
	}

	return applyFileSearchFieldValue(criteria, fieldFilter.FieldName, value)
}

func folderPathFilterValue(value any) (string, error) {
	path, err := common.AssertType[string](value)
	if err != nil {
		return "", err
	}

	return path, nil
}

func applyFileSearchFieldValue(criteria *fileSearchCriteria, fieldName, value string) error {
	switch fieldName {
	case "id":
		return applyFileSearchID(criteria, value)
	case searchFieldName:
		return applyFileSearchName(criteria, value)
	case searchFieldPathDisplay, searchFieldPathLower:
		return applyFileSearchPath(criteria, fieldName, value)
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedSearchField, fieldName)
	}
}

func applyFileSearchID(criteria *fileSearchCriteria, value string) error {
	criteria.id = strings.TrimSpace(value)
	if criteria.id == "" {
		return fmt.Errorf("%w: id is empty", ErrInvalidSearchFilter)
	}

	return nil
}

func applyFileSearchName(criteria *fileSearchCriteria, value string) error {
	criteria.name = strings.TrimSpace(value)
	if criteria.name == "" {
		return fmt.Errorf("%w: name is empty", ErrInvalidSearchFilter)
	}

	return nil
}

func applyFileSearchPath(criteria *fileSearchCriteria, fieldName, value string) error {
	path := strings.TrimSpace(value)
	if path == "" {
		return fmt.Errorf("%w: %s is empty", ErrInvalidSearchFilter, fieldName)
	}

	if criteria.filePath != "" && criteria.filePath != path {
		return fmt.Errorf("%w: path_display and path_lower conflict", ErrUnsupportedFilterMix)
	}

	criteria.filePath = path

	return nil
}

func validateFileSearchCriteria(criteria fileSearchCriteria, seen map[string]bool) (fileSearchCriteria, error) {
	if criteria.id != "" {
		if len(seen) > 1 {
			return fileSearchCriteria{}, fmt.Errorf("%w: id cannot be combined with other filters", ErrUnsupportedFilterMix)
		}

		return criteria, nil
	}

	if criteria.filePath != "" {
		if criteria.name != "" || seen[searchFieldFolderPath] {
			return fileSearchCriteria{}, fmt.Errorf(
				"%w: path lookup cannot include name or folder path",
				ErrUnsupportedFilterMix,
			)
		}

		return criteria, nil
	}

	if criteria.name != "" {
		if !seen[searchFieldFolderPath] {
			return fileSearchCriteria{}, fmt.Errorf(
				"%w: name search requires folder path filter %q (use empty string for root)",
				ErrInvalidSearchFilter,
				searchFieldFolderPath,
			)
		}

		return criteria, nil
	}

	if seen[searchFieldFolderPath] {
		return fileSearchCriteria{}, fmt.Errorf("%w: folder path alone is not a lookup", ErrInvalidSearchFilter)
	}

	return fileSearchCriteria{}, ErrInvalidSearchFilter
}
