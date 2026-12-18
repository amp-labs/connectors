package associations

import (
	"reflect"
	"testing"
)

func TestSelectionSubqueries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		objectName        string
		associatedObjects []string
		wantParentFields  []string
		wantSubqueries    []string
	}{
		{
			name: "no associated objects",
		},
		{
			name:              "standard child relationship",
			objectName:        "Account",
			associatedObjects: []string{"Contacts"},
			wantSubqueries:    []string{"SELECT FIELDS(STANDARD) FROM Contacts"},
		},
		{
			name:              "junction relationship",
			objectName:        "Opportunity",
			associatedObjects: []string{"Contacts"},
			wantSubqueries:    []string{"SELECT FIELDS(STANDARD) FROM OpportunityContactRoles"},
		},
		{
			name:              "parent relationship is case insensitive",
			objectName:        "OPPORTUNITY",
			associatedObjects: []string{"ACCOUNTS"},
			wantParentFields:  []string{"AccountId"},
		},
		{
			name:              "mixed relationships",
			objectName:        "Opportunity",
			associatedObjects: []string{"Accounts", "Contacts", "Tasks"},
			wantParentFields:  []string{"AccountId"},
			wantSubqueries: []string{
				"SELECT FIELDS(STANDARD) FROM OpportunityContactRoles",
				"SELECT FIELDS(STANDARD) FROM Tasks",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotParentFields, gotSubqueries := SelectionSubqueries(tt.objectName, tt.associatedObjects)
			if !reflect.DeepEqual(gotParentFields, tt.wantParentFields) {
				t.Errorf("SelectionSubqueries() parent fields = %v, want %v", gotParentFields, tt.wantParentFields)
			}
			if !reflect.DeepEqual(gotSubqueries, tt.wantSubqueries) {
				t.Errorf("SelectionSubqueries() subqueries = %v, want %v", gotSubqueries, tt.wantSubqueries)
			}
		})
	}
}
