package mockutils

import (
	"fmt"
	"sort"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

// Any represents a wildcard value used in response comparisons.
//
// When a field value in the expected response is set to Any{},
// the comparator only checks that the field exists in the actual response,
// without validating its concrete value.
//
// Example:
//
//	expected := &common.ReadResult{
//		Data: []common.ReadResultData{
//			{
//				Raw: map[string]any{
//					"id":        Any{},
//					"createdAt": Any{},
//					"status":    "active",
//				},
//			},
//		},
//	}
//
// In this example:
//   - "id" and "createdAt" must be present in the response
//   - their values can be anything
//   - "status" must equal "active"
//
// Private field is used to make the type non-empty and prevent
// accidental structural equivalence with other empty structs.
type Any struct {
	_ any
}

var ReadResultComparator = readResultComparator{}

type readResultComparator struct{}

// SubsetRaw checks that expected ReadResult.Raw is a subset of actual ReadResult.Raw
func (readResultComparator) SubsetRaw(actual, expected *common.ReadResult) *testutils.CompareResult {
	result := testutils.NewCompareResult()
	if len(actual.Data) < len(expected.Data) {
		result.AddDiff("expected at least %d data entries, got %d", len(expected.Data), len(actual.Data))
		return result
	}

	if len(expected.Data) == 0 || len(expected.Data[0].Raw) == 0 {
		invalidTest("please specify expected Raw response")
	}

	for i := range expected.Data {
		for field := range expected.Data[i].Raw {
			got, ok := actual.Data[i].Raw[field]
			exp := expected.Data[i].Raw[field]

			if _, anyValue := exp.(Any); anyValue {
				if !ok {
					result.AddDiff("Data[%d].Raw[%s] is missing", i, field)
				}
				// As long as any value is present we are good.
				continue
			}

			result.Assert(fmt.Sprintf("Data[%d].Raw[%s]", i, field), exp, got)
		}
	}

	return result
}

// SubsetFields checks that expected ReadResult.Fields is a subset of actual ReadResult.Fields
func (readResultComparator) SubsetFields(actual, expected *common.ReadResult) *testutils.CompareResult {
	result := testutils.NewCompareResult()
	if len(actual.Data) < len(expected.Data) {
		result.AddDiff("expected at least %d data entries, got %d", len(expected.Data), len(actual.Data))
		return result
	}

	if len(expected.Data) == 0 || len(expected.Data[0].Fields) == 0 {
		invalidTest("please specify expected Fields response")
	}

	for i := range expected.Data {
		for field, exp := range expected.Data[i].Fields {
			got, ok := actual.Data[i].Fields[field]

			if _, anyValue := exp.(Any); anyValue {
				if !ok {
					result.AddDiff("Data[%d].Raw[%s] is missing", i, field)
				}
				// As long as any value is present we are good.
				continue
			}

			result.Assert(fmt.Sprintf("Data[%d].Fields[%s]", i, field), exp, got)
		}
	}

	return result
}

// SubsetAssociationsRaw checks that actual ReadResult.Associations match the
// associations defined in the expected result.
//
// Association ordering is ignored. Associations are first grouped by ObjectId,
// then matched within each group. Multiple associations may share the same
// ObjectId, so matching within a group is also order-independent.
//
// The expected result defines the fields that must be present and match in
// each association. Actual associations may contain additional fields, but
// every actual association must be covered by the test. This ensures that
// newly returned associations or fields are not silently overlooked.
func (readResultComparator) SubsetAssociationsRaw(actual, expected *common.ReadResult) *testutils.CompareResult {
	result := testutils.NewCompareResult()
	if len(actual.Data) < len(expected.Data) {
		result.AddDiff("expected at least %d data entries, got %d", len(expected.Data), len(actual.Data))
		return result
	}

	for i := range expected.Data {
		message := fmt.Sprintf("Data[%d].Associations length", i)
		if !result.Assert(message, len(expected.Data[i].Associations), len(actual.Data[i].Associations)) {
			continue
		}

		for key, expectedAssociations := range expected.Data[i].Associations {
			actualAssociations, ok := actual.Data[i].Associations[key]
			if !ok {
				availableAssociations := datautils.FromMap(actual.Data[i].Associations).Keys()
				sort.Strings(availableAssociations)
				result.AddDiff("Data[%d].Associations[%s] missing, but has %v", i, key, availableAssociations)
				continue
			}

			if !result.Assert(fmt.Sprintf("Length(Data[%d].Associations[%s])", i, key),
				len(expectedAssociations), len(actualAssociations)) {
				continue
			}

			// Multiple associations can share the same ObjectId,
			// so group them before comparing their contents.
			actualLists, expectedLists := createAssociationIndexes(actualAssociations, expectedAssociations)

			actualObjectIds := actualLists.GetBucketSet()
			expectedObjectIds := expectedLists.GetBucketSet()

			// Match associations by ObjectId, independently of their original ordering.
			for objectId := range expectedObjectIds {
				if !actualObjectIds.Has(objectId) {
					result.AddDiff("Data[%d].Associations[%s].ObjectId %s is missing", i, key, objectId)
				} else {
					expectedList := expectedLists[objectId]
					actualList := actualLists[objectId]

					// Match expected associations against actual associations within this group.
					result.Merge(
						compareAssociationGroup(
							fmt.Sprintf("Data[%d].Associations[%s].ObjectId[%s]", i, key, objectId),
							actualList, expectedList),
					)
				}
			}

			// Ensure every ObjectId returned by the connector is covered by the test.
			for objectId := range actualObjectIds {
				if !expectedObjectIds.Has(objectId) {
					result.AddDiff("Data[%d].Associations[%s].ObjectId %s should be defined by test", i, key, objectId)
				}
			}
		}
	}

	return result
}

// Identifiers checks that actual rows have identifiers matching with expected.
// NOTE: Empty strings signify nothing should be compared.
func (c readResultComparator) Identifiers(actual *common.ReadResult,
	expected *common.ReadResult,
) *testutils.CompareResult {
	result := testutils.NewCompareResult()
	for index, datum := range expected.Data {
		if index >= len(actual.Data) {
			result.AddDiff("Data[%v] does not exist, cannot check Data[%v].Id", index, index)
			break
		}

		expectedID := datum.Id
		if expectedID != "" {
			actualID := actual.Data[index].Id
			result.Assert(fmt.Sprintf("Data[%v].Id", index), expectedID, actualID)
		}
	}

	return result
}

func invalidTest(message string) {
	panic("invalid test, there is no point to check if empty set belongs to any set; " + message)
}

func createAssociationIndexes(
	actual, expected []common.Association,
) (datautils.IndexedLists[string, common.Association], datautils.IndexedLists[string, common.Association]) {
	actualLists := make(datautils.IndexedLists[string, common.Association])
	for _, association := range actual {
		actualLists.Add(association.ObjectId, association)
	}

	expectedLists := make(datautils.IndexedLists[string, common.Association])
	for _, association := range expected {
		// Multiple associations can have the same object id.
		expectedLists.Add(association.ObjectId, association)
	}

	return actualLists, expectedLists
}

// compareAssociationGroup compares expected associations against actual
// associations without relying on their ordering.
//
// Each expected association must match a distinct actual association.
// Matching uses assertAssociationSubset, which compares only the fields defined
// in the expected association.
//
// Any expected association without a match and any actual association not
// covered by the test are reported as differences.
func compareAssociationGroup(
	groupName string,
	actualList, expectedList []common.Association,
) *testutils.CompareResult {
	result := testutils.NewCompareResult()

	if !result.Assert(
		fmt.Sprintf("%s length", groupName),
		len(expectedList), len(actualList),
	) {
		return result
	}

	// A single association has no matching ambiguity,
	// so compare it directly to retain detailed field-level differences.
	if len(expectedList) == 1 {
		result.Merge(assertAssociationSubset(groupName, actualList[0], expectedList[0]))

		return result
	}

	// Track matched actual associations to prevent one association from
	// satisfying multiple expected associations.
	matched := make([]bool, len(actualList))
	for _, expected := range expectedList {
		found := false

		for idx, actual := range actualList {
			if matched[idx] {
				continue
			}

			// Candidate differences are discarded unless the candidate
			// matches all fields defined by the expected association.
			candidate := testutils.NewCompareResult()
			candidate.Merge(assertAssociationSubset(groupName, actual, expected))

			if candidate.OK {
				matched[idx] = true
				found = true
				break
			}
		}

		if !found {
			result.AddDiff(
				"%s: no matching association found for test definition: %+v",
				groupName, expected,
			)
		}
	}

	// Report actual associations that were not covered by any test definition.
	for idx, actual := range actualList {
		if matched[idx] {
			continue
		}

		result.AddDiff(
			"%s: actual association is not covered by the test"+
				"\n\t\tRaw=%v"+
				"\n\t\tProviderAssociationMetadata=%v",
			groupName,
			actual.Raw,
			actual.ProviderAssociationMetadata,
		)
	}

	return result
}

// assertAssociationSubset checks that all fields defined in the expected association
// match the actual association.
//
// The comparison is a subset comparison: actual maps may contain additional
// fields, but every field defined in the expected maps must match. If the test
// does not define any fields for a map, the presence of actual fields is
// reported so that the test does not silently overlook them.
func assertAssociationSubset(groupName string, actual, expected common.Association) *testutils.CompareResult {
	result := testutils.NewCompareResult()

	if len(expected.ProviderAssociationMetadata) == 0 && len(actual.ProviderAssociationMetadata) > 0 {
		keys := datautils.Map[string, any](actual.ProviderAssociationMetadata).Keys()
		sort.Strings(keys)
		result.AddDiff(
			"%s->ProviderAssociationMetadata has properties, but test doesn't check any %v",
			groupName, keys,
		)

		return result
	}

	for metaKey, exp := range expected.ProviderAssociationMetadata {
		got := actual.ProviderAssociationMetadata[metaKey]
		message := fmt.Sprintf("%s->ProviderAssociationMetadata[%s]", groupName, metaKey)
		result.Assert(message, exp, got)
	}

	if len(expected.Raw) == 0 && len(actual.Raw) > 0 {
		keys := datautils.Map[string, any](actual.Raw).Keys()
		sort.Strings(keys)
		result.AddDiff("%s->Raw has properties, but test doesn't check any %v", groupName, keys)

		return result
	}

	for field, exp := range expected.Raw {
		got := actual.Raw[field]
		message := fmt.Sprintf("%s->Raw[%s]", groupName, field)
		result.Assert(message, exp, got)
	}

	return result
}
