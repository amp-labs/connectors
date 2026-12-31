package search

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/associations"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/reader"
)

// makeSOQL returns the SOQL query for the desired search operation.
// It fails if the params carry a raw filter that isn't a valid Salesforce raw filter.
func makeSOQL(params *common.SearchParams, token *reader.NextPageToken) (*core.SOQLBuilder, error) {
	parentFields, subqueries := associations.SelectionSubqueries(params.ObjectName, params.AssociatedObjects)
	soql := (&core.SOQLBuilder{}).
		SelectFields(params.Fields).
		// ID is always included so the response has a top-level ID for ReadResultRow.
		AddCaseInsensitiveFields("Id").
		AddCaseInsensitiveFields(parentFields...).
		SelectSubqueries(subqueries).
		From(params.ObjectName)

	if err := addWhereClauses(soql, params); err != nil {
		return nil, err
	}

	if token.AfterId != "" {
		soql.Where("Id > '" + token.AfterId + "'")
	}

	if params.Limit > 0 || token.AfterId != "" {
		soql.OrderBy("Id")
	}

	if params.Limit > 0 {
		soql.Limit(params.Limit)
	}

	return soql, nil
}

// addWhereClauses adds WHERE clauses to the SOQL query based on the params.
// Search params carry either field filters or a raw filter, never both (SearchParams.ValidateParams).
func addWhereClauses(soql *core.SOQLBuilder, params *common.SearchParams) error {
	if params.RawFilter != nil {
		filter, err := common.RawFilterAs[core.SOQLFilter](*params.RawFilter)
		if err != nil {
			return err
		}

		soql.WhereRawFilter(filter.Condition)

		return nil
	}

	// nolint:lll
	// https://developer.salesforce.com/docs/atlas.en-us.soql_sosl.meta/soql_sosl/sforce_api_calls_soql_select_comparisonoperators.htm
	for _, filter := range params.Filter.FieldFilters {
		if filter.Operator == common.FilterOperatorEQ {
			soql.Where(core.BuildSOQLEqCondition(filter.FieldName, filter.Value))
		}
	}

	return nil
}
