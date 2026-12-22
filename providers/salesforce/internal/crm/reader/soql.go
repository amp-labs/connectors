package reader

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/associations"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
)

const DefaultTimestampColumn = "SystemModstamp"

// NewSoqlBuilder returns the SOQL query for the desired read operation.
// The timestampColumn parameter specifies which field to use for Since/Until filtering
// (typically "SystemModstamp").
// It fails if the params carry a raw filter that isn't a valid Salesforce raw filter.
func NewSoqlBuilder(params common.ReadParams, timestampColumn string) (*core.SOQLBuilder, error) {
	parentFields, subqueries := associations.SelectionSubqueries(params.ObjectName, params.AssociatedObjects)
	soql := (&core.SOQLBuilder{}).
		SelectFields(params.Fields).
		// ID is always included so the response has a top-level ID for ReadResultRow.
		AddCaseInsensitiveFields("Id").
		AddCaseInsensitiveFields(parentFields...).
		SelectSubqueries(subqueries).
		From(params.ObjectName)

	if err := addWhereClauses(soql, params, timestampColumn); err != nil {
		return nil, err
	}

	return soql, nil
}

// addWhereClauses adds WHERE clauses to the SOQL query based on the config.
func addWhereClauses(soql *core.SOQLBuilder, config common.ReadParams, timestampColumn string) error {
	// If Since is not set, then we're doing a backfill. We read all rows (in pages)
	if !config.Since.IsZero() {
		soql.Where(timestampColumn + " > " + datautils.Time.FormatRFC3339inUTC(config.Since))
	}

	if !config.Until.IsZero() {
		soql.Where(timestampColumn + " <= " + datautils.Time.FormatRFC3339inUTC(config.Until))
	}

	if config.Deleted {
		soql.Where("IsDeleted = true")
	}

	if config.RawFilter != nil {
		filter, err := common.RawFilterAs[core.SOQLFilter](*config.RawFilter)
		if err != nil {
			return err
		}

		soql.WhereRawFilter(filter.Condition)
	}

	if config.BuilderFilter != nil {
		for _, ff := range config.BuilderFilter.FieldFilters {
			if ff.Operator != common.FilterOperatorEQ {
				continue
			}

			soql.Where(core.BuildSOQLEqCondition(ff.FieldName, ff.Value))
		}
	}

	return nil
}
