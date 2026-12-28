package document

import (
	"net/http"

	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
	"github.com/getkin/kin-openapi/openapi3"
)

func (p PathItem) RetrieveListResponseSchema(httpOperation HTTPOperation,
	locator ArrayLocator,
	arrayLocations map[string]ArrayLocation,
	propertyFlattener PropertyFlattener,
	operationFilter OperationFilter,
	mime string,
	autoSelectArrayItem bool,
) (*spec.Schema, bool, error) {
	operation, _ := p.selectOperation(httpOperation)
	if operation == nil {
		return nil, false, nil
	}

	if ok := operationFilter(p.urlPath, operation); !ok {
		// Omit this schema, operation for this object is not what we are looking for.
		return nil, false, nil
	}

	schema := extractSchema(operation, mime)
	if schema == nil {
		return nil, false, nil
	}

	result := &spec.Schema{
		// ObjectName must be assigned in the scripts.
		// If it was explicitly assigned by the script, the schema should be excluded from
		// the automatic naming algorithm. In other words, only schemas without an assigned object name
		// should participate in ShortestNameFromUrl and ShortestNameFromUrlWithFullFallback.
		ObjectName:  "",
		UrlPath:     p.urlPath,
		Operation:   string(httpOperation),
		QueryParams: getQueryParameters(operation),
		DisplayName: schema.Title,
		Origin: spec.SchemaOrigin{
			ResponseSchema: schema,
			ItemsSchemaRef: "",
			ItemsSchema:    nil,
		},
	}

	var (
		object *listObject
		err    error
	)

	if location, ok := arrayLocations[p.urlPath]; ok {
		object, err = extractItemsAtLocation(p.urlPath, schema, location)
	} else {
		object, err = extractListObjectForSchema(p.urlPath, schema, locator, autoSelectArrayItem)
	}

	if err != nil {
		result.Problem = err

		return result, true, nil // nolint:nilerr
	}

	result.Fields = object.GetFields(propertyFlattener)
	result.ResponseZoom = object.itemsZoom
	result.ResponseKey = object.itemsLocation
	result.Origin.ItemsSchemaRef = object.itemsSchemaRef
	result.Origin.ItemsSchema = object.itemsSchema
	result.Origin.ItemComponentName = schemaRefComponentName(object.itemsSchemaRef)

	return result, true, nil
}

func (p PathItem) selectOperation(httpOperation HTTPOperation) (*openapi3.Operation, bool) {
	switch httpOperation {
	case http.MethodGet:
		return p.delegate.Get, p.delegate.Get != nil
	case http.MethodPost:
		return p.delegate.Post, p.delegate.Post != nil
	case http.MethodPut:
		return p.delegate.Put, p.delegate.Put != nil
	case http.MethodPatch:
		return p.delegate.Patch, p.delegate.Patch != nil
	case http.MethodDelete:
		return p.delegate.Delete, p.delegate.Delete != nil
	default:
		// Bool will always be false for the default case. This operation is not what we are looking for.
		return p.delegate.Get, false
	}
}

func extractListObjectForSchema(
	endpointPath string, schema *openapi3.Schema, locator ArrayLocator, autoSelectArrayItem bool,
) (object *listObject, err error) {
	switch getSchemaType(schema) {
	case schemaTypeObject:
		return extractItemsFromArrayHolder(endpointPath, schema, locator, autoSelectArrayItem)
	case schemaTypeArray:
		return extractItemsFromArray(endpointPath, schema)
	case schemaTypeUnknown:
		// Even though OpenAPI doesn't explicitly state that the schema is of object type,
		// Attempt to process it as such.
		// It seems that some OpenAPI files are not that strict about such things. Ex: Pipedrive, Zendesk.
		return extractItemsFromArrayHolder(endpointPath, schema, locator, autoSelectArrayItem)
	default:
		return nil, createUnprocessableObjectError(endpointPath)
	}
}

type listObject struct {
	endpointPath   string
	responseSchema *openapi3.Schema
	itemsSchema    *openapi3.Schema
	itemsSchemaRef string
	itemsZoom      []string
	itemsLocation  string
	isDynamicItems bool
}

func (o *listObject) GetFields(propertyFlattener PropertyFlattener) spec.Fields {
	if o.isDynamicItems {
		return make(spec.Fields)
	}

	startingLocation := newRootFieldLocation(o.itemsSchema, o.itemsSchemaRef)

	return extractFields(o.endpointPath, propertyFlattener, o.itemsSchema, startingLocation)
}
