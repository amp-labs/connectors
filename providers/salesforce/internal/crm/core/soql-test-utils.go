package core

import (
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

// CheckSoqlQueryRequest is a mock condition used by the Salesforce tests.
// This utility simplifies SOQL query param verification ignoring the order of the fields in the FROM clause.
func CheckSoqlQueryRequest(expected string) mockcond.CustomCondition {
	return func(_ http.ResponseWriter, r *http.Request) bool {
		if r == nil || r.URL == nil {
			return false
		}

		query := r.URL.Query().Get("q")
		result := CompareSoqlQuery(query, expected)

		return result.OK
	}
}

// CompareSoqlQuery verifies that two SOQL queries are equivalent.
// The order of selected fields is ignored, while the rest of the query
// must match exactly.
func CompareSoqlQuery(actual, expected string) *testutils.CompareResult {
	result := testutils.NewCompareResult()

	actualQuery, ok := parseSOQLQuery(actual)
	if !ok {
		result.AddDiff("unable to parse SOQL query: %q", actual)
		return result
	}

	expectedQuery, ok := parseSOQLQuery(expected)
	if !ok {
		result.AddDiff("unable to parse SOQL query: %q", expected)
		return result
	}

	result.Merge(actualQuery.Compare(expectedQuery))

	return result
}

// testSoqlQuery represents a normalized SOQL query for comparison in tests.
// SelectFields contains the sorted SELECT fields, while Rest contains the
// remaining query with the SELECT field list replaced by a placeholder.
type testSoqlQuery struct {
	SelectFields []string
	Rest         string
}

// Compare reports whether two normalized SOQL queries are equivalent.
// SelectFields are compared without regard to order, while Rest must match exactly.
func (q testSoqlQuery) Compare(other *testSoqlQuery) *testutils.CompareResult {
	result := testutils.NewCompareResult()
	result.Assert("SOQL selected fields", other.SelectFields, q.SelectFields)
	result.Assert("SOQL query clauses", other.Rest, q.Rest)

	return result
}

// parseSOQLQuery extracts the SELECT fields and the remaining query.
// The SELECT fields are sorted to make their order irrelevant during comparison.
func parseSOQLQuery(query string) (*testSoqlQuery, bool) {
	const selectPattern = `(?is)\bSELECT\s+(.+)\s+FROM\b`

	matches := regexp.MustCompile(selectPattern).FindStringSubmatchIndex(query)
	if len(matches) != 4 {
		return nil, false
	}

	// FindStringSubmatchIndex returns pairs of start/end indexes:
	// [0:2] for the full match and [2:4] for the first capturing group.
	fieldsStart, fieldsEnd := matches[2], matches[3]

	fields := splitSoqlFields(query[fieldsStart:fieldsEnd])
	if fields == nil {
		return nil, false
	}

	sort.Strings(fields)

	return &testSoqlQuery{
		SelectFields: fields,
		Rest:         query[:fieldsStart] + "%v" + query[fieldsEnd:],
	}, true
}

func splitSoqlFields(selector string) []string {
	fields := make([]string, 0)
	start := 0
	depth := 0

	for idx, char := range selector {
		switch char {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return nil
			}
		case ',':
			if depth == 0 {
				fields = append(fields, strings.TrimSpace(selector[start:idx]))
				start = idx + 1
			}
		}
	}

	if depth != 0 {
		return nil
	}

	return append(fields, strings.TrimSpace(selector[start:]))
}
