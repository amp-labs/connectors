package core

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/internal/datautils"
)

// nolint:lll
const (
	// See `Limiting Result Rows` section on this webpage:
	// https://developer.salesforce.com/docs/atlas.en-us.soql_sosl.meta/soql_sosl/sforce_api_calls_soql_select_fields.htm
	identifiersLimit = 200

	SoqlSelectAllFields = "AMPERSAND-all"
)

// SOQLBuilder builder of Salesforce Object Query Language.
// It constructs query dynamically.
//
// Check the "SOQL and SOSL Reference" book:
// https://resources.docs.salesforce.com/latest/latest/en-us/sfdc/pdf/salesforce_soql_sosl.pdf
type SOQLBuilder struct {
	fields     []string
	subqueries []string
	selectAll  bool
	isCount    bool

	from    string
	where   []string
	orderBy string

	limit int64
}

// SelectFields sets the direct fields to select from the queried object,
// replacing any previously selected fields.
// When the query is rendered, SoqlSelectAllFields selects FIELDS(ALL) instead of explicit direct fields.
// Child-relationship subqueries are set via SelectSubqueries.
func (s *SOQLBuilder) SelectFields(fields datautils.StringSet) *SOQLBuilder {
	s.fields = fields.List()

	return s
}

// SelectSubqueries sets the child-relationship subqueries to include in the
// SELECT clause, replacing any previously selected subqueries.
func (s *SOQLBuilder) SelectSubqueries(queries []string) *SOQLBuilder {
	s.subqueries = queries

	return s
}

// AddCaseInsensitiveFields adds a direct field unless a case-insensitive match
// already exists in the selected fields.
// Use it to include connector-required fields, such as ID, without duplicating
// fields already selected by the caller in SelectFields.
func (s *SOQLBuilder) AddCaseInsensitiveFields(fields ...string) *SOQLBuilder {
	for _, field := range fields {
		if !containsField(s.fields, field) {
			s.fields = append(s.fields, field)
		}
	}

	return s
}

func (s *SOQLBuilder) From(from string) *SOQLBuilder {
	s.from = from

	return s
}

func (s *SOQLBuilder) Limit(limit int64) *SOQLBuilder {
	s.limit = limit

	return s
}

// OrderBy sorts the results by the given fields, ascending.
func (s *SOQLBuilder) OrderBy(fields ...string) *SOQLBuilder {
	s.orderBy = strings.Join(fields, ",")

	return s
}

func (s *SOQLBuilder) Where(condition string) *SOQLBuilder {
	if s.where == nil {
		s.where = make([]string, 0)
	}

	s.where = append(s.where, condition)

	return s
}

// WhereRawFilter adds a raw filter condition wrapped in parentheses, so the condition's own
// OR/AND grouping cannot bind with the other conditions, which are joined by AND.
func (s *SOQLBuilder) WhereRawFilter(condition string) *SOQLBuilder {
	return s.Where("(" + condition + ")")
}

func (s *SOQLBuilder) WithIDs(identifiers []string) *SOQLBuilder {
	// Decorate each id with quotes.
	for index, id := range identifiers {
		identifiers[index] = fmt.Sprintf("'%v'", id)
	}

	identifiersList := strings.Join(identifiers, ",")

	// nolint:lll
	// https://developer.salesforce.com/docs/atlas.en-us.soql_sosl.meta/soql_sosl/sforce_api_calls_soql_select_fields.htm
	return s.Where(fmt.Sprintf("Id IN (%v)", identifiersList))
}

// SelectCount sets the query to use COUNT() instead of field selection.
func (s *SOQLBuilder) SelectCount() *SOQLBuilder {
	s.isCount = true

	return s
}

type Soql struct {
	Query string
	Limit int64
}

func (s *SOQLBuilder) Build() Soql {
	result := Soql{}
	result.Query = fmt.Sprintf(
		"SELECT %s FROM %s",
		s.selectClause(),
		s.from,
	)

	if s.selectAll {
		// If all fields are to be returned then we must limit to avoid error.
		// Error example: `The SOQL FIELDS function must have a LIMIT of at most 200`
		if s.limit > identifiersLimit {
			s.limit = identifiersLimit
		}
	}

	if len(s.where) != 0 {
		result.Query += " WHERE " + strings.Join(s.where, " AND ")
	}

	if len(s.orderBy) != 0 {
		result.Query += " ORDER BY " + s.orderBy
	}

	if s.limit > 0 {
		limit := strconv.FormatInt(s.limit, 10)
		result.Query += " LIMIT " + limit
		result.Limit = s.limit
	}

	return result
}

// QueryEndpoint returns the REST resource that runs a SOQL query: queryAll when the query
// must be able to return deleted and archived records, query otherwise.
// The query resource never returns deleted or archived records, whatever the WHERE clause says,
// so reads and searches with a raw filter use queryAll and let the filter decide which of those
// are returned.
// https://developer.salesforce.com/docs/atlas.en-us.api_rest.meta/api_rest/resources_queryall.htm
func QueryEndpoint(includeDeletedAndArchived bool) string {
	if includeDeletedAndArchived {
		return "queryAll"
	}

	return "query"
}

// BuildSOQLEqCondition builds a SOQL equality condition for a field and value.
// String values are single-quoted and escaped to prevent SOQL injection.
func BuildSOQLEqCondition(fieldName string, value any) string {
	switch v := value.(type) {
	case string:
		escaped := strings.ReplaceAll(v, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, "'", `\'`)

		return fmt.Sprintf("%s = '%s'", fieldName, escaped)
	case bool:
		return fmt.Sprintf("%s = %t", fieldName, v)
	default:
		return fmt.Sprintf("%s = %v", fieldName, v)
	}
}

func (s *SOQLBuilder) selectClause() string {
	if s.isCount {
		return "COUNT()"
	}

	set := datautils.NewSet[string]()
	if slices.Contains(s.fields, SoqlSelectAllFields) {
		set.AddOne("FIELDS(ALL)")

		s.selectAll = true
	} else {
		set.Add(s.fields)
	}

	for _, query := range s.subqueries {
		set.AddOne("(" + query + ")")
	}

	return strings.Join(set.List(), ",")
}

// containsField checks if a field exists in the fields list (case-insensitive).
// e.g. containsField(["Id", "Name", "AccountId"], "accountid") -> true.
func containsField(fields []string, fieldName string) bool {
	fieldLower := strings.ToLower(fieldName)
	for _, field := range fields {
		if strings.ToLower(field) == fieldLower {
			return true
		}
	}

	return false
}
