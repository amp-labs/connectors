package document

import "github.com/getkin/kin-openapi/openapi3"

// ArrayLocator is a procedure that decides if field name is related to the object name.
// Below you can find the common cases.
type ArrayLocator func(objectName, fieldName string) bool

// ArrayLocation points at the array of items inside a response schema. It mirrors how jsonquery navigates JSON:
// Zoom is the path of properties to walk through, and Key names the property holding the array.
// An empty Key refers to the schema reached by Zoom itself.
//
// Zooming into an array property lands on its items. This makes it possible to describe an array of arrays:
//
//	{"data": [[{"id": 1}]]}	->	ArrayLocation{Zoom: []string{"data"}, Key: ""}
type ArrayLocation struct {
	Zoom []string
	Key  string
}

// PropertyFlattener is used to inherit fields from nested object moving them to the top level.
// Ex:
//
//	{
//		"a":1,
//		"b":2,
//		"grouping": {
//			"c":3,
//			"d":4,
//		},
//		"e":5
//	}
//
// If we return true on "grouping" fieldName then it will be flattened with the resulting
// list of fields becoming "a", "b", "c", "d", "e".
type PropertyFlattener func(objectName, fieldName string) bool

// OperationFilter callback that filters REST operations based on endpoint parameters.
// Return true if the operation should be kept, false to omit.
type OperationFilter func(objectName string, operation *openapi3.Operation) bool
