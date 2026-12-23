package associations

// SelectionSubqueries returns the fields and SOQL subqueries required to fetch
// the specified associated objects.
//
// Child relationships are fetched using SOQL subqueries. Parent relationships
// are handled differently: the reference field on the current object is
// returned in parentFields so the associated parent can be fetched separately.
//
// Example:
//
//	SELECT
//	    FIELDS(ALL),
//	    (SELECT FIELDS(STANDARD) FROM OpportunityContactRoles)
//	FROM Opportunity
//	LIMIT 200
func SelectionSubqueries(objectName string, associatedObjects []string) (parentFields, subqueries []string) {
	if len(associatedObjects) == 0 {
		return nil, nil
	}

	for _, associatedObject := range associatedObjects {
		parentFields, subqueries = addFieldForAssociation(parentFields, subqueries, objectName, associatedObject)
	}

	return parentFields, subqueries
}

// addFieldForAssociation adds a field or subquery for an associated object.
func addFieldForAssociation(fields, subqueries []string,
	objectName, assocObj string,
) (outFields, outSubqueries []string) {
	// Parent relationships cannot be queried using a child relationship subquery.
	// Instead, select the field on the current object that references the parent.
	// The associated parent object can then be fetched using that reference.
	if isParentRelationship(objectName, assocObj) {
		parentField := getParentFieldName(objectName, assocObj)
		if parentField != "" {
			// AssociatedObjects implies that the parent reference should be fetched,
			// even if it was not explicitly included in ReadParams.Fields or
			// SearchParams.Fields. Salesforce only returns requested fields.
			fields = append(fields, parentField)
		}

		return fields, subqueries
	}

	// Check for junction relationship (child relationship that maps to a different object)
	relationshipName, _, isJunction := getJunctionRelationship(objectName, assocObj)
	if isJunction {
		// Use the mapped relationship name for SOQL subquery
		// e.g., (SELECT FIELDS(STANDARD) FROM OpportunityContactRoles)
		subqueries = append(subqueries, "SELECT FIELDS(STANDARD) FROM "+relationshipName)

		return fields, subqueries
	}

	// Standard child relationship
	// Generates subqueries like: (SELECT FIELDS(STANDARD) FROM Contacts)
	// Just standard fields for now, because salesforce errors out > 200 fields on an object.
	// Source: https://www.infallibletechie.com/2023/04/parent-child-records-in-salesforce-soql-using-rest-api.html
	subqueries = append(subqueries, "SELECT FIELDS(STANDARD) FROM "+assocObj)

	return fields, subqueries
}
