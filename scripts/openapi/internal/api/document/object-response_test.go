package document

import (
	"errors"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestExtractItemsAtLocation(t *testing.T) {
	t.Parallel()

	record := openapi3.NewSchemaRef("#/components/schemas/Trip", openapi3.NewObjectSchema())
	flat := openapi3.NewArraySchema()
	flat.Items = record
	nested := openapi3.NewArraySchema()
	nested.Items = flat.NewRef()

	response := openapi3.NewObjectSchema().
		WithProperty("flat", flat).
		WithProperty("nested", nested).
		WithProperty("wrapper", openapi3.NewObjectSchema().WithProperty("items", flat))

	tests := []struct {
		name        string
		location    ArrayLocation
		expectedErr error
	}{
		{name: "Key only", location: ArrayLocation{Key: "flat"}},
		{name: "Zoom through object", location: ArrayLocation{Zoom: []string{"wrapper"}, Key: "items"}},
		{name: "Zoom into array of arrays", location: ArrayLocation{Zoom: []string{"nested"}}},
		{
			name:        "Zoom into flat array finds no inner array",
			location:    ArrayLocation{Zoom: []string{"flat"}},
			expectedErr: ErrUnprocessableObject,
		},
		{
			name:        "Unknown property",
			location:    ArrayLocation{Zoom: []string{"missing"}, Key: "items"},
			expectedErr: ErrUnprocessableObject,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			object, err := extractItemsAtLocation("/trips", response, tt.location)
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("error = %v, want %v", err, tt.expectedErr)
			}

			if err == nil && object.itemsSchemaRef != record.Ref {
				t.Errorf("itemsSchemaRef = %q, want %q", object.itemsSchemaRef, record.Ref)
			}
		})
	}
}
