package naming

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestTextUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Text
		wantErr error
	}{
		{name: "String", input: `{"id":"abc-123"}`, want: "abc-123"},
		{name: "Numeric string is kept verbatim", input: `{"id":"007"}`, want: "007"},
		{name: "Empty string", input: `{"id":""}`, want: ""},
		{name: "Integer", input: `{"id":42}`, want: "42"},
		{name: "Negative integer", input: `{"id":-17}`, want: "-17"},
		{name: "Whole float drops decimals", input: `{"id":3.0}`, want: "3"},
		{name: "Exponent notation", input: `{"id":1e3}`, want: "1000"},
		{name: "Decimal is preserved", input: `{"id":12.75}`, want: "12.75"},
		{name: "Null leaves empty text", input: `{"id":null}`, want: ""},
		{name: "Missing field", input: `{}`, want: ""},
		{name: "Boolean is rejected", input: `{"id":true}`, wantErr: ErrInvalidJSONFormat},
		{name: "Object is rejected", input: `{"id":{"a":1}}`, wantErr: ErrInvalidJSONFormat},
		{name: "Array is rejected", input: `{"id":[1]}`, wantErr: ErrInvalidJSONFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var output struct {
				ID Text `json:"id"`
			}

			err := json.Unmarshal([]byte(tt.input), &output)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if output.ID != tt.want {
				t.Errorf("got %q, want %q", output.ID, tt.want)
			}
		})
	}
}
