package core

import (
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm/associations"
	"github.com/spyzhov/ajson"
)

// GetRecords returns the records from the response.
func GetRecords(node *ajson.Node) ([]map[string]any, error) {
	records, err := jsonquery.New(node).ArrayRequired("records")
	if err != nil {
		return nil, err
	}

	return jsonquery.Convertor.ArrayToMap(records)
}

// GetNextRecordsURL returns the URL for the next page of results.
func GetNextRecordsURL(node *ajson.Node) (string, error) {
	return jsonquery.New(node).StrWithDefault("nextRecordsUrl", "")
}

// GetDataMarshallerForSearch returns a marshaller that fills Associations in ReadResultRow for connector.
func GetDataMarshallerForSearch(params *common.SearchParams) common.MarshalFunc {
	selectAllFields := params.Fields.Has(SoqlSelectAllFields)

	return getDataMarshaller(params.ObjectName, params.AssociatedObjects, selectAllFields)
}

// GetDataMarshallerForRead returns a marshaller that fills Associations in ReadResultRow for connector.
func GetDataMarshallerForRead(params common.ReadParams) common.MarshalFunc {
	selectAllFields := params.Fields.Has(SoqlSelectAllFields)

	return getDataMarshaller(params.ObjectName, params.AssociatedObjects, selectAllFields)
}

func getDataMarshaller(objectName string, associatedObjects []string, selectAll bool) common.MarshalFunc {
	return func(records []map[string]any, fields []string) ([]common.ReadResultRow, error) {
		data := make([]common.ReadResultRow, len(records))

		// Go through each record, attach associations (if any) to the record and
		// convert the record to a common.ReadResultRow.
		for idx, record := range records {
			recordMap := common.ToStringMap(record)

			// Extract the ID of the record.
			id, _ := recordMap.GetCaseInsensitive("Id")
			idStr, _ := id.(string)

			var readFields map[string]any
			if selectAll {
				readFields = common.ExtractAllLowercaseFieldsFromRaw(record)
				// Attributes is a metadata which cannot be requested using SOQL.
				// However, it is returned in the raw response.
				// It would be wrong to return this data as part of fields.
				delete(readFields, "attributes")
			} else {
				readFields = common.ExtractLowercaseFieldsFromRaw(fields, record)
			}

			data[idx] = common.ReadResultRow{
				Fields: readFields,
				Raw:    record,
				Id:     idStr,
			}

			asts := associations.ExtractAssociations(recordMap, objectName, associatedObjects)

			if len(asts) > 0 {
				data[idx].Associations = asts
			}
		}

		return data, nil
	}
}
