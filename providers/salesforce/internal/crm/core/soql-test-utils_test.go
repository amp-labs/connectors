package core

import (
	"testing"
)

func TestCompareSoqlQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		actual   string
		expected string
		want     bool
	}{
		{
			name:     "missing FROM clause",
			actual:   "SELECT Name",
			expected: "SELECT Name FROM opportunity",
			want:     false,
		},
		{
			name:     "malformed expected query",
			actual:   "SELECT Name FROM opportunity",
			expected: "SELECT Name",
			want:     false,
		},
		{
			name:     "empty selector",
			actual:   "SELECT  FROM opportunity",
			expected: "SELECT Name FROM opportunity",
			want:     false,
		},
		{
			name:     "where query clauses must match",
			actual:   "SELECT Id,Name FROM opportunity WHERE IsDeleted = true",
			expected: "SELECT Name,Id FROM opportunity WHERE IsRemoved = false",
			want:     false,
		},
		{
			name:     "unexpected selected field is rejected",
			actual:   "SELECT Id,Name,Amount FROM opportunity WHERE IsDeleted = false",
			expected: "SELECT Id,Name FROM opportunity WHERE IsDeleted = false",
			want:     false,
		},
		{
			name:     "field order is ignored and nested selections stay together",
			actual:   "SELECT (SELECT Id,ContactId FROM OpportunityContactRoles),Name,Id FROM opportunity WHERE IsDeleted = false",
			expected: "SELECT Id,Name,(SELECT Id,ContactId FROM OpportunityContactRoles) FROM opportunity WHERE IsDeleted = false",
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := CompareSoqlQuery(tt.actual, tt.expected)

			if result.OK != tt.want {
				t.Errorf("CompareSoqlQuery().OK = %t, want %t; diff: %v", result.OK, tt.want, result.Diff)
			}
		})
	}
}
