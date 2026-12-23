package core

import "github.com/amp-labs/connectors/common/readhelper"

// GetObjectIdField returns the field location of the object's record identifier.
// Salesforce uses the "Id" field as the primary identifier for almost all sObjects.
func GetObjectIdField(objectName string) readhelper.IdFieldQuery {
	return readhelper.IdFieldQuery{Field: "Id"}
}
