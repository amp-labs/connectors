package reader

import (
	"errors"
	"fmt"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/associations"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/spyzhov/ajson"
)

// afterIDPageTokenPrefix starts a NextPage token that resumes a capped read after a record Id.
// Salesforce's own next page tokens are URL paths, so they never start with it.
const afterIDPageTokenPrefix = "after-id:"

var errMissingRecordID = errors.New("salesforce record has no Id")

func GetRecords(node *ajson.Node) ([]*ajson.Node, error) {
	return jsonquery.New(node).ArrayRequired("records")
}

// MakeFilterRecords returns a records filter that determines the next-page
// token for a Salesforce query.
//
// Salesforce does not require connector-side record filtering here. The
// function only determines how pagination should continue.
//
// There are two pagination strategies:
//
//   - Queries without a SOQL LIMIT use Salesforce-managed pagination through
//     the nextRecordsUrl response field.
//
//   - Queries with a SOQL LIMIT use connector-managed after-id pagination.
//     The next-page token contains the Id of the last returned record, allowing
//     the next query to resume after that record.
//
// The effective SOQL limit is used to determine which strategy applies.
// It is taken from core.Soql because the SOQL builder may impose a limit
// independently of the page size requested by the caller.
//
// nolint:lll
// https://developer.salesforce.com/docs/platform/salesforce-soql-sosl/guide/sforce-api-calls-soql-select-fields.html#bounded-and-unbounded-queries
func MakeFilterRecords(soql core.Soql) common.RecordsFilterFunc {
	if soql.Limit == 0 {
		// Without a SOQL LIMIT, use Salesforce-managed pagination.
		return readhelper.MakeIdentityFilterFunc(func(node *ajson.Node) (string, error) {
			return jsonquery.New(node).StrWithDefault("nextRecordsUrl", "")
		})
	}

	return func(params common.ReadParams,
		nodeResponse *ajson.Node,
		nodeRecords []*ajson.Node,
	) (records []*ajson.Node, nextPage string, err error) {
		// The effective SOQL limit determines whether the query is capped.
		//
		// This limit can originate from two places:
		//   - ReadParams.PageSize, when the caller specifies a page size.
		//   - The SOQL builder, which imposes a limit of 200 when AMPERSAND-all
		//     is selected, as required by the Salesforce API.
		nextPage, err = createAfterIdNextPageToken(nodeResponse, nodeRecords, params.ObjectName, soql.Limit)

		// nodeRecords are unfiltered, but this can be done here.

		return nodeRecords, nextPage, err
	}
}

// createAfterIdNextPageToken determines whether a capped SOQL query has
// another page and, if so, creates a token that resumes after the last
// returned record.
//
// A capped query cannot rely on Salesforce-managed nextRecordsUrl pagination.
// Instead, the connector checks the query's totalSize and uses the last
// returned record Id to construct an internal after-id token.
//
// If totalSize is unavailable, queryLimit is used as the default. This
// conservatively assumes that the query may have reached its limit, avoiding
// the risk of silently skipping records.
func createAfterIdNextPageToken(response *ajson.Node,
	records []*ajson.Node,
	objectName string,
	queryLimit int64,
) (string, error) {
	nextPageToken, err := jsonquery.New(response).StrWithDefault("nextRecordsUrl", "")
	if err != nil || nextPageToken != "" {
		// Next page with RelativePath format.
		return nextPageToken, err
	}

	if len(records) == 0 {
		// There is no next page for AfterId format.
		return "", nil
	}

	// actualSize counts the rows of the whole query, across all of its batches.
	// If it is missing, assume the cap was reached: one extra query is cheaper than lost rows.
	actualSize, err := jsonquery.New(response).IntegerWithDefault("totalSize", queryLimit)
	if err != nil {
		return "", err
	}

	if actualSize < queryLimit {
		// The query returned fewer records than its limit, so it is complete.
		return "", nil
	}

	// Resume after the last record returned by the current query.
	lastRecord := records[len(records)-1]
	fieldQuery := core.GetObjectIdField(objectName)

	lastId, err := jsonquery.New(lastRecord, fieldQuery.Zoom...).StringRequired(fieldQuery.Field)
	if err != nil || lastId == "" {
		return "", fmt.Errorf(
			"%w: cannot resume a capped read without the last record's Id", errMissingRecordID,
		)
	}

	nextPageToken = afterIDPageTokenPrefix + lastId

	return nextPageToken, nil
}

// MakeDataMarshaller creates a marshaller for Salesforce query records.
//
// When specific fields are selected, only those fields are extracted.
// When AMPERSAND-all is selected, all fields from the raw response are
// extracted, except for non-selectable fields.
//
// The marshaller also attaches the requested associations to each record,
// deriving them from the raw response.
func MakeDataMarshaller(params common.ReadParams) common.MarshalFromNodeFunc {
	selectAllFields := params.Fields.Has(core.SoqlSelectAllFields)

	return readhelper.ChainedMarshaller(
		// Process objects normally.
		readhelper.MakeMarshaledDataFuncWithId(
			makeRecordTransformer(selectAllFields, params.Fields.List()),
			core.GetObjectIdField(params.ObjectName),
		),
		// Attach requested associations derived from the raw response.
		attachAssociations(params.ObjectName, params.AssociatedObjects),
	)
}

// makeRecordTransformer creates a record transformer that extracts either
// the requested fields or all available fields from the raw Salesforce record.
//
// When all fields are selected, the response's Attributes metadata is excluded
// because it is not a selectable record field.
func makeRecordTransformer(selectAll bool, fields []string) common.RecordTransformer {
	return func(node *ajson.Node) (map[string]any, error) {
		record, err := jsonquery.Convertor.ObjectToMap(node)
		if err != nil {
			return nil, err
		}

		if selectAll {
			readFields := common.ExtractAllLowercaseFieldsFromRaw(record)
			// Attributes is a metadata which cannot be requested using SOQL.
			delete(readFields, "attributes")

			return readFields, nil
		}

		return common.ExtractLowercaseFieldsFromRaw(fields, record), nil
	}
}

// attachAssociations returns a post-processor that extracts the requested
// associations from each record's raw record response and attaches them
// to the corresponding result row.
func attachAssociations(objectName string, associatedObjects []string) readhelper.RowPostProcessor {
	return func(rows []common.ReadResultRow) error {
		for idx, record := range rows {
			recordMap := common.ToStringMap(record.Raw)

			// Store associations at this slice location.
			rows[idx].Associations = associations.ExtractAssociations(recordMap, objectName, associatedObjects)
		}

		return nil
	}
}
