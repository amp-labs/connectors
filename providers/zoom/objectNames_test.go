package zoom

import "testing"

// addTimeFilterParams only sends from/to for incremental objects, so every mandatoryDateObjects must be incremental.
func TestMandatoryDateObjectsAreIncremental(t *testing.T) {
	t.Parallel()

	for _, name := range mandatoryDateObjects.List() {
		if !incrementalObjects.Has(name) {
			t.Errorf("%q is in mandatoryDateObjects but not incrementalObjects", name)
		}
	}
}
