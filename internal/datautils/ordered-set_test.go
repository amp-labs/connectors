package datautils

import (
	"testing"

	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestOrderedSetAddRemoveList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		initial    []string
		add        []string
		remove     []string
		addOne     []string
		want       []string
		wantHas    []string
		wantNotHas []string
	}{
		{
			name: "empty set",
			want: []string{},
		},
		{
			name:    "construction omits repeated values",
			initial: []string{"first", "second", "first"},
			want:    []string{"first", "second"},
			wantHas: []string{"first", "second"},
		},
		{
			name:    "add omits repeated values",
			initial: []string{"first", "second"},
			add:     []string{"third", "second", "fourth"},
			want:    []string{"first", "second", "third", "fourth"},
			wantHas: []string{"first", "second", "third", "fourth"},
		},
		{
			name:    "add one omits an existing value",
			initial: []string{"first", "second"},
			addOne:  []string{"second"},
			want:    []string{"first", "second"},
			wantHas: []string{"first", "second"},
		},
		{
			name:       "remove deletes an existing value",
			initial:    []string{"first", "second", "third"},
			remove:     []string{"second"},
			want:       []string{"first", "third"},
			wantHas:    []string{"first", "third"},
			wantNotHas: []string{"second"},
		},
		{
			name:       "remove leaves an absent value unchanged",
			initial:    []string{"first", "second"},
			remove:     []string{"third"},
			want:       []string{"first", "second"},
			wantHas:    []string{"first", "second"},
			wantNotHas: []string{"third"},
		},
		{
			name:    "readding a removed value appends it",
			initial: []string{"first", "second", "first"},
			add:     []string{"third", "second", "fourth"},
			remove:  []string{"second"},
			addOne:  []string{"second"},
			want:    []string{"first", "third", "fourth", "second"},
			wantHas: []string{"first", "second", "third", "fourth"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			set := NewOrderedSetFromList(tt.initial)
			set.Add(tt.add)
			for _, value := range tt.remove {
				set.Remove(value)
			}
			for _, value := range tt.addOne {
				set.AddOne(value)
			}

			result := testutils.NewCompareResult()
			result.Assert("List", tt.want, set.List())
			result.Assert("wantHas length", len(tt.wantHas), len(set.unique))
			result.Assert("unique values", NewSet(tt.wantHas...), set.unique)

			for _, value := range tt.wantHas {
				result.Assert("Has("+value+")", true, set.Has(value))
			}

			for _, value := range tt.wantNotHas {
				result.Assert("Has("+value+")", false, set.Has(value))
			}

			result.Validate(t, tt.name)
		})
	}
}
