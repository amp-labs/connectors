package reader

import (
	"strings"
	"testing"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"gotest.tools/v3/assert"
)

func TestSoqlBuilderWithIDs(t *testing.T) {
	t.Parallel()

	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName: "Account",
		// Note: fields doesn't preserve order of elements.
		// To simplify test only one element is included.
		Fields: datautils.NewSet("shippingstreet"),
	}, DefaultTimestampColumn)
	assert.NilError(t, err)

	{
		// SOQL builder must produce query matching documentation.
		// nolint:lll
		// https://developer.salesforce.com/docs/atlas.en-us.soql_sosl.meta/soql_sosl/sforce_api_calls_soql_select_fields.htm
		soql.WithIDs(
			[]string{
				"001ak00000OQ4RxAAL",
				"001ak00000OQ4RyAAL",
				"001ak00000OQ4TZAA1",
				"001ak00000OQ4TbAAL",
				"001ak00000OQ4VBAA1",
				"001ak00000OQ4VCAA1",
			})

		output := soql.Build().Query
		result := core.CompareSoqlQuery(
			output,
			"SELECT Id,shippingstreet FROM Account WHERE Id IN ("+
				"'001ak00000OQ4RxAAL',"+
				"'001ak00000OQ4RyAAL',"+
				"'001ak00000OQ4TZAA1',"+
				"'001ak00000OQ4TbAAL',"+
				"'001ak00000OQ4VBAA1',"+
				"'001ak00000OQ4VCAA1')",
		)
		result.Validate(t, "SOQL query")
	}
}

func TestSoqlBuilderWithParentAssociation(t *testing.T) {
	t.Parallel()

	// Test that AccountId is added to SOQL when accounts is requested as association
	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName:        "opportunity",
		Fields:            datautils.NewSet("Name", "Amount"),
		AssociatedObjects: []string{"accounts"},
	}, DefaultTimestampColumn)
	assert.NilError(t, err)

	output := soql.Build().Query
	// AccountId should be included in the SELECT clause
	// Note: field order may vary, so we just check for presence
	assert.Assert(t, containsFieldInSOQL(output, "AccountId"),
		"AccountId should be in SOQL query when accounts is requested as association")
	assert.Assert(t, containsFieldInSOQL(output, "Name"), "Name should be in SOQL query")
	assert.Assert(t, containsFieldInSOQL(output, "Amount"), "Amount should be in SOQL query")
	assert.Assert(t, strings.Contains(output, "FROM opportunity"), "FROM clause should be present")
}

func TestSoqlBuilderWithJunctionAssociation(t *testing.T) {
	t.Parallel()

	// Test that OpportunityContactRoles subquery is added to SOQL when contacts is requested
	// as association for Opportunity
	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName:        "opportunity",
		Fields:            datautils.NewSet("Name", "Amount"),
		AssociatedObjects: []string{"contacts"},
	}, DefaultTimestampColumn)
	assert.NilError(t, err)

	output := soql.Build().Query
	// OpportunityContactRoles subquery should be included in the SELECT clause
	assert.Assert(t, strings.Contains(output, "(SELECT FIELDS(STANDARD) FROM OpportunityContactRoles)"),
		"OpportunityContactRoles subquery should be in SOQL query when contacts is requested as association for Opportunity")
	assert.Assert(t, containsFieldInSOQL(output, "Name"), "Name should be in SOQL query")
	assert.Assert(t, containsFieldInSOQL(output, "Amount"), "Amount should be in SOQL query")
	assert.Assert(t, strings.Contains(output, "FROM opportunity"), "FROM clause should be present")
}

func TestSoqlBuilderDefaultTimestampColumn(t *testing.T) {
	t.Parallel()

	since := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	until := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName: "Account",
		Fields:     datautils.NewSet("Name"),
		Since:      since,
		Until:      until,
	}, DefaultTimestampColumn)
	assert.NilError(t, err)

	output := soql.Build().Query
	assert.Assert(t, strings.Contains(output, "SystemModstamp > 2024-01-15T00:00:00Z"),
		"default field should use SystemModstamp for Since, got: %s", output)
	assert.Assert(t, strings.Contains(output, "SystemModstamp <= 2024-06-15T00:00:00Z"),
		"default field should use SystemModstamp for Until, got: %s", output)
}

func TestSoqlBuilderCustomTimestampColumn(t *testing.T) {
	t.Parallel()

	since := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	until := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)

	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName: "Account",
		Fields:     datautils.NewSet("Name"),
		Since:      since,
		Until:      until,
	}, "LastModifiedDate")
	assert.NilError(t, err)

	output := soql.Build().Query
	assert.Assert(t, strings.Contains(output, "LastModifiedDate > 2024-01-15T00:00:00Z"),
		"custom field should use LastModifiedDate for Since, got: %s", output)
	assert.Assert(t, strings.Contains(output, "LastModifiedDate <= 2024-06-15T00:00:00Z"),
		"custom field should use LastModifiedDate for Until, got: %s", output)
	assert.Assert(t, !strings.Contains(output, "SystemModstamp"),
		"custom field should not contain SystemModstamp, got: %s", output)
}

func TestSoqlBuilderNoSinceUntilOmitsTimestampColumn(t *testing.T) {
	t.Parallel()

	soql, err := NewSoqlBuilder(common.ReadParams{
		ObjectName: "Account",
		Fields:     datautils.NewSet("Name"),
	}, "LastModifiedDate")
	assert.NilError(t, err)

	output := soql.Build().Query
	assert.Assert(t, !strings.Contains(output, "LastModifiedDate"),
		"should not include timestamp column when Since/Until are not set, got: %s", output)
	assert.Assert(t, !strings.Contains(output, "WHERE"),
		"should not have WHERE clause when no filters set, got: %s", output)
}

// containsFieldInSOQL checks if a field name appears in the SOQL SELECT clause.
func containsFieldInSOQL(soql, fieldName string) bool {
	// Simple check: look for the field name in the SELECT clause
	// This is a basic implementation - in production you might want more robust parsing
	selectStart := 0

	if idx := findString(soql, "SELECT "); idx != -1 {
		selectStart = idx + 7 // len("SELECT ")
	}

	selectEnd := findTopLevelFrom(soql[selectStart:])

	if selectEnd == -1 {
		return false
	}

	selectClause := soql[selectStart : selectStart+selectEnd]

	return findString(selectClause, fieldName) != -1
}

func findTopLevelFrom(soql string) int {
	depth := 0
	for i := 0; i <= len(soql)-len(" FROM"); i++ {
		switch soql[i] {
		case '(':
			depth++
		case ')':
			depth--
		}

		if depth == 0 && soql[i:i+len(" FROM")] == " FROM" {
			return i
		}
	}

	return -1
}

func findString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}

	return -1
}
