package salesforce

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestSearch(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseUnknownObject := testutils.DataFromFile(t, "unknown-object.json")
	responseLeadsFirstPage := testutils.DataFromFile(t, "read-list-leads.json")
	responseListContacts := testutils.DataFromFile(t, "read-list-contacts.json")
	responseOpportunityWithAccount := testutils.DataFromFile(t, "read-opportunity-with-account.json")
	responseOpportunityWithContacts := testutils.DataFromFile(t, "read-opportunity-with-contacts.json")

	tests := []testconn.TestCaseSearch{
		{
			Name:         "Read object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.SearchParams{ObjectName: "Account"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:         "At least one search filter is requested",
			Input:        common.SearchParams{ObjectName: "Account", Fields: connectors.Fields("id")},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingSearchFilters},
		},
		{
			Name: "Limited search returns an after-id token when the page is full",
			Input: common.SearchParams{
				ObjectName: "Leads",
				Fields:     connectors.Fields("Id"),
				Filter:     connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
				Limit:      2,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT Id FROM Leads WHERE Name = 'Paris' ORDER BY Id LIMIT 2",
					),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"totalSize": 2,
					"done": true,
					"records": [
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000001AAA"},
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000002AAA"}
					]
				}`),
			}.Server(),
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{"id": "00Q000000000001AAA"},
					Raw: map[string]any{
						"attributes": map[string]any{"type": "Lead"}, "Id": "00Q000000000001AAA",
					},
					Id: "00Q000000000001AAA",
				}, {
					Fields: map[string]any{"id": "00Q000000000002AAA"},
					Raw: map[string]any{
						"attributes": map[string]any{"type": "Lead"}, "Id": "00Q000000000002AAA",
					},
					Id: "00Q000000000002AAA",
				}},
				NextPage: "after-id:00Q000000000002AAA",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Limited search resumes after the last ID and ends when the remaining page is short",
			Input: common.SearchParams{
				ObjectName: "Leads",
				Fields:     connectors.Fields("Id"),
				Filter:     connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
				Limit:      2,
				NextPage:   "after-id:00Q000000000002AAA",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT Id FROM Leads WHERE Name = 'Paris' AND Id > '00Q000000000002AAA' ORDER BY Id LIMIT 2",
					),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"totalSize": 1,
					"done": true,
					"records": [
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000003AAA"}
					]
				}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     1,
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Correct error message is understood from JSON response",
			Input: common.SearchParams{
				ObjectName: "Accout",
				Fields:     connectors.Fields("Name"),
				Filter:     connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
			},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseUnknownObject),
			}.Server(),
			ExpectedErrs: []error{
				testutils.StringError("sObject type 'Accout' is not supported"),
			},
		},
		{
			Name: "Next page URL is resolved, when provided with a string",
			Input: common.SearchParams{
				ObjectName: "Leads",
				Fields:     connectors.Fields("Id"),
				Filter:     connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					mockcond.QueryParam("q", "SELECT Id FROM Leads WHERE Name = 'Paris'"),
				},
				Then: mockserver.Response(http.StatusOK, responseLeadsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     8,
				NextPage: "/services/data/v60.0/query/01g3A00007lZwLKQA0-2000",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Filter value with quotes is escaped and cannot change the query logic",
			Input: common.SearchParams{
				ObjectName: "contact",
				Fields:     connectors.Fields("Id"),
				Filter:     connectors.SearchFilter{}.FilterBy("email", common.FilterOperatorEQ, "x' OR email != 'x"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					mockcond.QueryParam("q", `SELECT Id FROM contact WHERE email = 'x\' OR email != \'x'`),
				},
				Then: mockserver.Response(http.StatusOK, responseLeadsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     8,
				NextPage: "/services/data/v60.0/query/01g3A00007lZwLKQA0-2000",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Successful search with chosen fields",
			Input: common.SearchParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("Department", "AssistantName"),
				Filter:     connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT Id,AssistantName,Department FROM contacts WHERE Name = 'Paris'",
					),
				},
				Then: mockserver.Response(http.StatusOK, responseListContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 20,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"department":    "Finance",
						"assistantname": "Jean Marie",
					},
					Raw: map[string]any{
						"AccountId":     "001ak00000OKNPHAA5",
						"Department":    "Finance",
						"AssistantName": "Jean Marie",
						"Description":   nil,
					},
				}},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Search Opportunity with Accounts association - AccountId added to SOQL and association extracted",
			Input: common.SearchParams{
				ObjectName:        "opportunity",
				Fields:            connectors.Fields("Name", "Amount", "StageName"),
				Filter:            connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
				AssociatedObjects: []string{"accounts"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					// Id and AccountId are always added when needed; order may vary.
					crm.CheckSoqlQueryRequest(
						"SELECT %v FROM opportunity WHERE Name = 'Paris'",
						"Id", "Name", "Amount", "StageName", "AccountId",
					),
				},
				Then: mockserver.Response(http.StatusOK, responseOpportunityWithAccount),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{
					{
						Id: "006ak00000OQ4RxAAL",
						Fields: map[string]any{
							"name":      "Test Opportunity 1",
							"amount":    50000.00,
							"stagename": "Prospecting",
						},
						Associations: map[string][]common.Association{
							"accounts": {
								{
									ObjectId: "001ak00000OKNPHAA5",
									Raw:      nil, // Parent relationships have empty Raw - workflow layer will fetch
								},
							},
						},
						Raw: map[string]any{
							"Id":        "006ak00000OQ4RxAAL",
							"Name":      "Test Opportunity 1",
							"AccountId": "001ak00000OKNPHAA5",
							"Amount":    50000.00,
							"StageName": "Prospecting",
						},
					},
					{
						Id: "006ak00000OQ4RyAAL",
						Fields: map[string]any{
							"name":      "Test Opportunity 2",
							"amount":    30000.00,
							"stagename": "Qualification",
						},
						// No association when AccountId is null
						Associations: nil,
						Raw: map[string]any{
							"Id":        "006ak00000OQ4RyAAL",
							"Name":      "Test Opportunity 2",
							"AccountId": nil,
							"Amount":    30000.00,
							"StageName": "Qualification",
						},
					},
				},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Search Opportunity with Contacts association via junction - " +
				"OpportunityContactRoles subquery added and ContactIds extracted",
			Input: common.SearchParams{
				ObjectName:        "opportunity",
				Fields:            connectors.Fields("Name", "Amount", "StageName"),
				Filter:            connectors.SearchFilter{}.FilterBy("Name", common.FilterOperatorEQ, "Paris"),
				AssociatedObjects: []string{"contacts"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					// Id is always added; OpportunityContactRoles subquery order may vary.
					crm.CheckSoqlQueryRequest("SELECT %v FROM opportunity WHERE Name = 'Paris'",
						"Id", "Name", "Amount", "StageName",
						"(SELECT FIELDS(STANDARD) FROM OpportunityContactRoles)",
					),
				},
				Then: mockserver.Response(http.StatusOK, responseOpportunityWithContacts),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 1,
				Data: []common.ReadResultRow{
					{
						Id: "006ak00000OQ4RxAAL",
						Fields: map[string]any{
							"name":      "Test Opportunity",
							"amount":    50000.00,
							"stagename": "Prospecting",
						},
						Associations: map[string][]common.Association{
							"contacts": {
								{
									ObjectId: "003ak000003dQCGAA2",
									Raw:      nil, // Junction relationships have empty Raw - workflow layer will fetch Contact records
								},
								{
									ObjectId: "003ak000003dQCDAA2",
									Raw:      nil, // Junction relationships have empty Raw - workflow layer will fetch Contact records
								},
							},
						},
						Raw: map[string]any{
							"Id":        "006ak00000OQ4RxAAL",
							"Name":      "Test Opportunity",
							"Amount":    50000.00,
							"StageName": "Prospecting",
							"attributes": map[string]any{
								"type": "Opportunity",
								"url":  "/services/data/v60.0/sobjects/Opportunity/006ak00000OQ4RxAAL",
							},
							"OpportunityContactRoles": map[string]any{
								"totalSize": 2.0,
								"done":      true,
								"records": []any{
									map[string]any{
										"Id":        "00kak00000OQ4RxAAL",
										"ContactId": "003ak000003dQCGAA2",
										"Role":      "Decision Maker",
										"attributes": map[string]any{
											"type": "OpportunityContactRole",
											"url":  "/services/data/v60.0/sobjects/OpportunityContactRole/00kak00000OQ4RxAAL",
										},
									},
									map[string]any{
										"Id":        "00kak00000OQ4RyAAL",
										"ContactId": "003ak000003dQCDAA2",
										"Role":      "Influencer",
										"attributes": map[string]any{
											"type": "OpportunityContactRole",
											"url":  "/services/data/v60.0/sobjects/OpportunityContactRole/00kak00000OQ4RyAAL",
										},
									},
								},
							},
						},
					},
				},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableSearcher, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}
