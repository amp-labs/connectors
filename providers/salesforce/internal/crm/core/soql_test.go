package core

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestBuildSOQLEqCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		fieldName string
		value     any
		want      string
	}{
		{
			name:      "String value is quoted",
			fieldName: "Email",
			value:     "jane@example.com",
			want:      "Email = 'jane@example.com'",
		},
		{
			name:      "Single quotes cannot close the string literal",
			fieldName: "email",
			value:     "x' OR email != 'x",
			want:      `email = 'x\' OR email != \'x'`,
		},
		{
			name:      "Backslash cannot escape the closing quote",
			fieldName: "email",
			value:     `x\' OR email != \'x`,
			want:      `email = 'x\\\' OR email != \\\'x'`,
		},
		{
			name:      "Boolean is unquoted",
			fieldName: "IsDeleted",
			value:     false,
			want:      "IsDeleted = false",
		},
		{
			name:      "Number is unquoted",
			fieldName: "NumberOfEmployees",
			value:     float64(42),
			want:      "NumberOfEmployees = 42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := BuildSOQLEqCondition(tt.fieldName, tt.value); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckQueryParamSoql(t *testing.T) {
	t.Parallel()

	expectedFields := []string{
		"Id",
		"Name",
		"(SELECT Id,ContactId FROM OpportunityContactRoles)",
	}
	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{
			name:  "field order is ignored and nested selections stay together",
			query: "SELECT (SELECT Id,ContactId FROM OpportunityContactRoles),Name,Id FROM opportunity WHERE IsDeleted = false",
			want:  true,
		},
		{
			name:  "template suffix must match",
			query: "SELECT (SELECT Id,ContactId FROM OpportunityContactRoles),Name,Id FROM opportunity WHERE IsDeleted = true",
			want:  false,
		},
		{
			name:  "unexpected selected field is rejected",
			query: "SELECT (SELECT Id,ContactId FROM OpportunityContactRoles),Name,Id,Amount FROM opportunity WHERE IsDeleted = false",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(
				http.MethodGet,
				"/?"+url.Values{"q": {tt.query}}.Encode(),
				nil,
			)
			condition := CheckQueryParamSoql(
				"SELECT %v FROM opportunity WHERE IsDeleted = false",
				expectedFields...,
			)

			if got := condition(httptest.NewRecorder(), request); got != tt.want {
				t.Errorf("queryParamHasFields() = %t, want %t", got, tt.want)
			}
		})
	}
}
