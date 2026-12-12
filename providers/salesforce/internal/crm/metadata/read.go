package metadata

import (
	"errors"
	"strings"

	"github.com/amp-labs/connectors/common"
)

var ErrCannotReadMetadata = errors.New("cannot read object metadata, it is possible you don't have the correct permissions set") // nolint:lll

// See https://developer.salesforce.com/docs/atlas.en-us.244.0.api.meta/api/sforce_api_calls_describesobjects_describesobjectresult.htm.
// NOTE: doc page is for SOAP API, but REST API returns the same result.
//
//nolint:lll
type describeSObjectResult struct {
	Name   string        `json:"name"`
	Label  string        `json:"label"`
	Fields []fieldResult `json:"fields" validate:"required"`
}

// See https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_describesobjects_describesobjectresult.htm#field.
//
//nolint:lll
type fieldResult struct {
	// Field name used in API calls, such as create(), delete(), and query().
	Name        string `json:"name"`
	DisplayName string `json:"label"`

	// https://developer.salesforce.com/docs/atlas.en-us.244.0.api.meta/api/sforce_api_calls_describesobjects_describesobjectresult.htm#FieldType
	Type string `json:"type"`

	PicklistValues []picklistValue `json:"picklistValues"`
	ReferenceTo    []string        `json:"referenceTo"`

	Autonumber        *bool `json:"autonumber,omitempty"`
	Calculated        *bool `json:"calculated,omitempty"`
	Createable        *bool `json:"createable,omitempty"`
	Updateable        *bool `json:"updateable,omitempty"`
	Custom            *bool `json:"custom,omitempty"`
	Nillable          *bool `json:"nillable,omitempty"`
	DefaultedOnCreate *bool `json:"defaultedOnCreate,omitempty"`
}

type picklistValue struct {
	DisplayName string `json:"label"`
	Value       string `json:"value"`
}

func (r describeSObjectResult) transformToFields() map[string]common.FieldMetadata {
	fieldsMap := make(map[string]common.FieldMetadata)

	for _, field := range r.Fields {
		fieldName := strings.ToLower(field.Name)
		fieldsMap[fieldName] = field.transformToFieldMetadata()
	}

	return fieldsMap
}

// See https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_describesobjects_describesobjectresult.htm#field
//
// Salesforce doesn't have a native concept of "read-only" fields, so we use some other
// fields to determine if a field is read-only.
//
//nolint:lll
func (f fieldResult) isReadOnly() bool {
	return (f.Autonumber != nil && *f.Autonumber) ||
		(f.Calculated != nil && *f.Calculated) ||
		(f.Createable != nil && !*f.Createable && f.Updateable != nil && !*f.Updateable)
}

func (f fieldResult) transformToFieldMetadata() common.FieldMetadata { //nolint:cyclop
	var (
		valueType common.ValueType
		values    []common.FieldValue
	)

	// Based on type property map value to Ampersand value type.
	// See https://developer.salesforce.com/docs/atlas.en-us.object_reference.meta/object_reference/field_types.htm
	switch f.Type {
	case "string", "textarea", "url", "email", "id", "phone":
		valueType = common.ValueTypeString
	case "reference":
		valueType = common.ValueTypeReference
	case "boolean":
		valueType = common.ValueTypeBoolean
	case "int":
		valueType = common.ValueTypeInt
	case "double", "currency", "percent":
		valueType = common.ValueTypeFloat
	case "date":
		valueType = common.ValueTypeDate
	case "datetime":
		valueType = common.ValueTypeDateTime
	case "picklist", "combobox":
		valueType = common.ValueTypeSingleSelect
		values = f.getFieldValues()
	case "multipicklist":
		valueType = common.ValueTypeMultiSelect
		values = f.getFieldValues()
	default:
		valueType = common.ValueTypeOther
	}

	return common.FieldMetadata{
		DisplayName:  f.DisplayName,
		ValueType:    valueType,
		ProviderType: f.Type,
		ReadOnly:     new(f.isReadOnly()),
		IsCustom:     f.Custom,
		IsRequired:   f.isRequired(),
		Values:       values,
		ReferenceTo:  f.getReferenceTo(),
	}
}

func (f fieldResult) getReferenceTo() []string {
	if f.Type == "reference" && len(f.ReferenceTo) > 0 {
		return f.ReferenceTo
	}

	return nil
}

func (f fieldResult) getFieldValues() []common.FieldValue {
	result := make([]common.FieldValue, len(f.PicklistValues))
	for index, option := range f.PicklistValues {
		result[index] = common.FieldValue{
			Value:        option.Value,
			DisplayValue: option.DisplayName,
		}
	}

	return result
}

// isRequired returns whether the field must be supplied when creating a record.
// Salesforce only defines "required" in the context of CREATE (not update).
//
// A field is required on create when all of the following are true:
//   - it is createable
//   - it is not nillable (cannot be null)
//   - it is not defaulted on create (Salesforce will not autopopulate it)
//
// nolint:lll
// Reference: https://salesforce.stackexchange.com/questions/260294/in-order-to-check-if-a-field-is-required-or-not-is-the-result-of-isnillable-met
func (f fieldResult) isRequired() *bool {
	// Platform-populated fields are never required inputs.
	if f.Autonumber != nil && *f.Autonumber || f.Calculated != nil && *f.Calculated {
		return new(false)
	}

	// Cannot determine without all three metadata flags.
	if f.Createable == nil || f.Nillable == nil || f.DefaultedOnCreate == nil {
		return nil
	}

	// Required when createable, non-nillable, and not defaulted by Salesforce.
	return new(*f.Createable && !*f.Nillable && !*f.DefaultedOnCreate)
}
