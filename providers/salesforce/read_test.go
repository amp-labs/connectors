package salesforce

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/salesforce/internal/crm"
	crmcore "github.com/amp-labs/connectors/providers/salesforce/internal/crm/core"
	"github.com/amp-labs/connectors/test/utils/mockutils"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockcond"
	"github.com/amp-labs/connectors/test/utils/mockutils/mockserver"
	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestRead(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseUnknownObject := testutils.DataFromFile(t, "unknown-object.json")
	responseLeadsFirstPage := testutils.DataFromFile(t, "read-list-leads.json")
	responseListContacts := testutils.DataFromFile(t, "read-list-contacts.json")
	responseOpportunityWithAccount := testutils.DataFromFile(t, "read-opportunity-with-account.json")
	responseOpportunityWithContacts := testutils.DataFromFile(t, "read-opportunity-with-contacts.json")
	compositeErrorResponse := testutils.DataFromFile(t, "../internal/crm/metadata/test/composite-error-response.json")
	compositeAccountsResponse := testutils.DataFromFile(t, "../internal/crm/metadata/test/composite-list-accounts.json")

	longField := strings.Repeat("x", 2_000)

	tests := []testconn.TestCaseRead{
		{
			Name:         "Read object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.ReadParams{ObjectName: "leads"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:  "Correct error message is understood from JSON response",
			Input: common.ReadParams{ObjectName: "leads", Fields: connectors.Fields("Name")},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseUnknownObject),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest, testutils.StringError("sObject type 'Accout' is not supported"),
			},
		},
		{
			Name:  "Oversized URL uses composite API and returns subrequest error",
			Input: common.ReadParams{ObjectName: "Account", Fields: connectors.Fields(longField, "Id")},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/services/data/v60.0/composite"),
					compositeRequestBodyCondition("SELECT Id, " + longField + " FROM Account"),
				},
				Then: mockserver.Response(http.StatusOK, compositeErrorResponse),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("HTTP status 400"),
			},
		},
		{
			Name:  "Oversized URL uses composite API and parses successful Account rows",
			Input: common.ReadParams{ObjectName: "Account", Fields: connectors.Fields(longField, "Id")},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.MethodPOST(),
					mockcond.Path("/services/data/v60.0/composite"),
					compositeRequestBodyCondition("SELECT Id, " + longField + " FROM Account"),
				},
				Then: mockserver.Response(http.StatusOK, compositeAccountsResponse),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{
					{
						Id:     "001ak00000VYVFdAAP",
						Fields: map[string]any{"id": "001ak00000VYVFdAAP"},
						Raw:    map[string]any{"Id": "001ak00000VYVFdAAP"},
					},
					{
						Id:     "001ak00000VXkDXAA1",
						Fields: map[string]any{"id": "001ak00000VXkDXAA1"},
						Raw:    map[string]any{"Id": "001ak00000VXkDXAA1"},
					},
				},
				Done: true,
			},
		},
		{
			Name:  "Incorrect key in payload",
			Input: common.ReadParams{ObjectName: "leads", Fields: connectors.Fields("Name")},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusOK, `{
					"garbage": {}
				}`),
			}.Server(),
			ExpectedErrs: []error{jsonquery.ErrKeyNotFound},
		},
		{
			Name:  "Incorrect data type in payload",
			Input: common.ReadParams{ObjectName: "leads", Fields: connectors.Fields("Name")},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusOK, `{
					"records": {}
				}`),
			}.Server(),
			ExpectedErrs: []error{jsonquery.ErrNotArray},
		},
		{
			Name:  "Next page cursor may be missing in payload",
			Input: common.ReadParams{ObjectName: "leads", Fields: connectors.Fields("Name")},
			Server: mockserver.Fixed{
				Setup: mockserver.ContentJSON(),
				Always: mockserver.ResponseString(http.StatusOK, `
				{
				  "records": []
				}`),
			}.Server(),
			Expected:     &common.ReadResult{Done: true, Data: []common.ReadResultRow{}},
			ExpectedErrs: nil,
		},
		{
			Name:  "Next page URL is resolved, when provided with a string",
			Input: common.ReadParams{ObjectName: "leads", Fields: connectors.Fields("City")},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest("SELECT Id,City FROM leads"),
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
			Name: "Successful read with chosen fields",
			Input: common.ReadParams{
				ObjectName: "contacts",
				Fields:     connectors.Fields("Department", "AssistantName"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT %v FROM contacts",
						"Id", "AssistantName", "Department",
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
			Name: "Read Opportunity with Accounts association - AccountId added to SOQL and association extracted",
			Input: common.ReadParams{
				ObjectName:        "opportunity",
				Fields:            connectors.Fields("Name", "Amount", "StageName"),
				AssociatedObjects: []string{"accounts"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						// Id and AccountId are always added when needed; order may vary.
						"SELECT %v FROM opportunity",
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
			Name: "Read Opportunity with Contacts association via junction - " +
				"OpportunityContactRoles subquery added and ContactIds extracted",
			Input: common.ReadParams{
				ObjectName:        "opportunity",
				Fields:            connectors.Fields("Name", "Amount", "StageName"),
				AssociatedObjects: []string{"contacts"},
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						// Id is always added; OpportunityContactRoles subquery order may vary.
						"SELECT %v FROM opportunity",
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
		{
			Name: "Page size caps the query sorted by Id, and a full capped query resumes after the last Id",
			Input: common.ReadParams{
				ObjectName: "leads",
				Fields:     connectors.Fields("City"),
				Since:      time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
				PageSize:   2,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT Id,City FROM leads WHERE SystemModstamp > 2024-01-02T03:04:05Z ORDER BY Id LIMIT 2",
					),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"totalSize": 2,
					"done": true,
					"records": [
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000001AAA", "City": "Oslo"},
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000002AAA", "City": "Lima"}
					]
				}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     2,
				NextPage: "after-id:00Q000000000002AAA",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Capped read resumes after the Id in the page token and ends when the cap is not reached",
			Input: common.ReadParams{
				ObjectName: "leads",
				Fields:     connectors.Fields("City"),
				PageSize:   2,
				NextPage:   "after-id:00Q000000000002AAA",
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest(
						"SELECT Id,City FROM leads WHERE Id > '00Q000000000002AAA' ORDER BY Id LIMIT 2",
					),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"totalSize": 1,
					"done": true,
					"records": [
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000003AAA", "City": "Pune"}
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
			Name: "Capped query with more batches follows the Salesforce next page URL",
			Input: common.ReadParams{
				ObjectName: "leads",
				Fields:     connectors.Fields("City"),
				PageSize:   3,
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/services/data/v60.0/query"),
					crm.CheckSoqlQueryRequest("SELECT Id,City FROM leads ORDER BY Id LIMIT 3"),
				},
				Then: mockserver.ResponseString(http.StatusOK, `{
					"totalSize": 3,
					"done": false,
					"nextRecordsUrl": "/services/data/v60.0/query/01g000000000001AAA-2",
					"records": [
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000001AAA", "City": "Oslo"},
						{"attributes": {"type": "Lead"}, "Id": "00Q000000000002AAA", "City": "Lima"}
					]
				}`),
			}.Server(),
			Comparator: testconn.ComparatorPagination,
			Expected: &common.ReadResult{
				Rows:     2,
				NextPage: "/services/data/v60.0/query/01g000000000001AAA-2",
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Malformed after-id page token is rejected",
			Input: common.ReadParams{
				ObjectName: "leads",
				Fields:     connectors.Fields("City"),
				PageSize:   2,
				NextPage:   "after-id:00Q' OR Name != '",
			},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrNextPageInvalid},
		},
	}

	for _, tt := range tests {
		// nolint:varnamelen
		t.Run(tt.Name, func(t *testing.T) {
			t.Parallel()

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnector(tt.Server.URL)
			})
		})
	}
}

func TestReadPardot(t *testing.T) { //nolint:funlen,gocognit,cyclop,maintidx
	t.Parallel()

	responseMissingHeader := testutils.DataFromFile(t, "pardot/read/emails/err-missing-header.json")
	responseMissingQuery := testutils.DataFromFile(t, "pardot/read/emails/err-missing-query.json")
	responseEmailsFirstPage := testutils.DataFromFile(t, "pardot/read/emails/1-first-page.json")
	responseEmailsEmptyPage := testutils.DataFromFile(t, "pardot/read/emails/2-empty-page.json")
	responseProspects := testutils.DataFromFile(t, "pardot/read/prospects.json")

	pardotHeader := http.Header{
		"Pardot-Business-Unit-Id": []string{"test-business-unit-id"},
	}

	tests := []testconn.TestCaseRead{
		{
			Name:         "Read object must be included",
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingObjects},
		},
		{
			Name:         "At least one field is requested",
			Input:        common.ReadParams{ObjectName: "emails"},
			Server:       mockserver.Dummy(),
			ExpectedErrs: []error{common.ErrMissingFields},
		},
		{
			Name:  "Error Missing Header message is understood",
			Input: common.ReadParams{ObjectName: "emails", Fields: connectors.Fields("id")},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseMissingHeader),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("A required header is missing: Pardot-Business-Unit-Id header not found on request."),
			},
		},
		{
			Name:  "Error Missing Query message is understood",
			Input: common.ReadParams{ObjectName: "emails", Fields: connectors.Fields("id")},
			Server: mockserver.Fixed{
				Setup:  mockserver.ContentJSON(),
				Always: mockserver.Response(http.StatusBadRequest, responseMissingQuery),
			}.Server(),
			ExpectedErrs: []error{
				common.ErrBadRequest,
				testutils.StringError("One or more required parameters are missing: fields"),
			},
		},
		{
			Name: "Read emails first page",
			Input: common.ReadParams{
				ObjectName: "eMaILs",
				Fields:     connectors.Fields("name", "subject"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v5/objects/emails"),
					mockcond.QueryParam("limit", "1000"),
					mockcond.Or{
						mockcond.QueryParam("fields", "name,subject"),
						mockcond.QueryParam("fields", "subject,name"),
					},
					mockcond.Header(pardotHeader),
				},
				Then: mockserver.Response(http.StatusOK, responseEmailsFirstPage),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 2,
				Data: []common.ReadResultRow{{
					Fields: map[string]any{
						"name":    "Sending first email ever",
						"subject": "Few Moments Later",
					},
					Raw: map[string]any{
						"id":         float64(34277860),
						"clientType": "Web",
						"updatedAt":  "2025-05-16T11:27:08-07:00",
					},
				}, {
					Fields: map[string]any{
						"name":    "Second email, on the roll",
						"subject": "Second email, unbelievable",
					},
					Raw: map[string]any{
						"id":         float64(34277863),
						"clientType": "Web",
						"updatedAt":  "2025-05-16T11:29:03-07:00",
					},
				}},
				NextPage: "https://pi.demo.pardot.com/api/v5/objects/emails?fields=id,name,subject,clientType,prospectId,listEmailId,updatedAt&nextPageToken=eyJvcmRlckJ5IjoiIiwiZmlsdGVycyI6W10sImxpbWl0IjoxLCJyZXN1bWVWYWx1ZSI6eyJpZCI6MzQyNzc4NjN9LCJwYWdlIjoyLCJyZWNDb3VudCI6MiwiZXhwaXJlVGltZSI6IjIwMjUtMDUtMTZUMjA6Mzc6MTMtMDc6MDAiLCJkZWxldGVkIjpudWxsfQ==", // nolint:lll
				Done:     false,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Incremental read of emails last empty page",
			Input: common.ReadParams{
				ObjectName: "eMaILs",
				Fields:     connectors.Fields("name"),
				Since: time.Date(2024, 9, 19, 4, 30, 45, 600,
					time.FixedZone("UTC-8", -8*60*60)),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v5/objects/emails"),
					mockcond.QueryParam("limit", "1000"),
					mockcond.QueryParam("fields", "name"),
					mockcond.QueryParam("sentAtAfterOrEqualTo", "2024-09-19T04:30:45-08:00"),
					mockcond.Header(pardotHeader),
				},
				Then: mockserver.Response(http.StatusOK, responseEmailsEmptyPage),
			}.Server(),
			Expected: &common.ReadResult{
				Rows:     0,
				Data:     []common.ReadResultRow{},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read Emails using next page token",
			Input: common.ReadParams{
				ObjectName: "eMaILs",
				Fields:     connectors.Fields("name"),
				Since: time.Date(2024, 9, 19, 4, 30, 45, 600,
					time.FixedZone("UTC-8", -8*60*60)),
				NextPage: testconn.URLTestServer + "/api/v5/objects/emails?fields=id,name,subject,clientType,prospectId,listEmailId,updatedAt&nextPageToken=eyJvcmRlckJ5IjoiIiwiZmlsdGVycyI6W10sImxpbWl0IjoxLCJyZXN1bWVWYWx1ZSI6eyJpZCI6MzQyNzc4NjN9LCJwYWdlIjoyLCJyZWNDb3VudCI6MiwiZXhwaXJlVGltZSI6IjIwMjUtMDUtMTZUMjA6Mzc6MTMtMDc6MDAiLCJkZWxldGVkIjpudWxsfQ==", // nolint:lll
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v5/objects/emails"),
					// Provider API doesn't allow these query parameters alongside with nextPageToken.
					mockcond.QueryParamsMissing("sentAtAfterOrEqualTo", "limit"),
					mockcond.Header(pardotHeader),
				},
				Then: mockserver.Response(http.StatusOK, responseEmailsEmptyPage),
			}.Server(),
			Expected: &common.ReadResult{
				Rows:     0,
				Data:     []common.ReadResultRow{},
				NextPage: "",
				Done:     true,
			},
			ExpectedErrs: nil,
		},
		{
			Name: "Read prospects with custom field",
			Input: common.ReadParams{
				ObjectName: "prospects",
				Fields:     connectors.Fields("hobby__c"),
			},
			Server: mockserver.Conditional{
				Setup: mockserver.ContentJSON(),
				If: mockcond.And{
					mockcond.Path("/api/v5/objects/prospects"),
					mockcond.QueryParam("limit", "1000"),
					mockcond.QueryParam("fields", "hobby__c"),
					mockcond.Header(pardotHeader),
				},
				Then: mockserver.Response(http.StatusOK, responseProspects),
			}.Server(),
			Comparator: testconn.ComparatorSubsetRead,
			Expected: &common.ReadResult{
				Rows: 3,
				Data: []common.ReadResultRow{{
					Id: "55389571",
					Fields: map[string]any{
						"hobby__c": nil,
					},
					Raw: map[string]any{
						"id":           float64(55389571),
						"email":        "a.alexander@sample.com",
						"firstName":    "Athenasius",
						"lastName":     "Alexander",
						"biography__c": nil,
						"hobby__c":     nil,
					},
				}, {
					Id: "55389574",
					Fields: map[string]any{
						"hobby__c": nil,
					},
					Raw: map[string]any{
						"id":           float64(55389574),
						"email":        "spidey@test.com",
						"firstName":    "Man",
						"lastName":     "Spider",
						"biography__c": nil,
						"hobby__c":     nil,
					},
				}, {
					Id: "64629229",
					Fields: map[string]any{
						"hobby__c": "swimming",
					},
					Raw: map[string]any{
						"id":           float64(64629229),
						"email":        "b.loretta@sample.com",
						"firstName":    "Loretta",
						"lastName":     "Burke",
						"biography__c": nil,
						"hobby__c":     "swimming",
					},
				}},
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

			tt.Run(t, func() (testconn.TestableReader, error) {
				return constructTestConnectorAccountEngagement(tt.Server.URL)
			})
		})
	}
}

func constructTestConnectorWithTimestampColumn(
	serverURL, field string, alternateObjects map[common.ObjectName]bool,
) (*Connector, error) {
	connector, err := NewConnector(
		WithAuthenticatedClient(mockutils.NewClient()),
		WithWorkspace("test-workspace"),
		WithModule(providers.ModuleSalesforceCRM),
		WithTimestampColumn(field, alternateObjects),
	)
	if err != nil {
		return nil, err
	}

	connector.SetBaseURL(mockutils.ReplaceURLOrigin(connector.moduleInfo.BaseURL, serverURL))

	if connector.crmAdapter != nil {
		connector.crmAdapter.SetUnitTestBaseURL(mockutils.ReplaceURLOrigin(connector.HTTPClient().Base, serverURL))
	}

	return connector, nil
}

func constructTestConnector(serverURL string) (*Connector, error) {
	return constructTestConnectorGeneral(serverURL, providers.ModuleSalesforceCRM)
}

func constructTestConnectorAccountEngagement(serverURL string) (*Connector, error) {
	return constructTestConnectorGeneral(serverURL, providers.ModuleSalesforceAccountEngagement)
}

func constructTestConnectorAccountEngagementDemo(serverURL string) (*Connector, error) {
	return constructTestConnectorGeneral(serverURL, providers.ModuleSalesforceAccountEngagementDemo)
}

func constructTestConnectorGeneral(serverURL string, module common.ModuleID) (*Connector, error) {
	connector, err := NewConnector(
		WithAuthenticatedClient(mockutils.NewClient()),
		WithWorkspace("test-workspace"),
		WithModule(module),
		WithMetadata(map[string]string{
			"isDemo":         "true",
			"businessUnitId": "test-business-unit-id",
		}),
	)
	if err != nil {
		return nil, err
	}

	// for testing we want to redirect calls to our mock server
	// Some methods still live directly on the connector struct
	// and not under nested adapter so this should be preserved.
	connector.SetBaseURL(mockutils.ReplaceURLOrigin(connector.moduleInfo.BaseURL, serverURL))

	if connector.crmAdapter != nil {
		connector.crmAdapter.SetUnitTestMockServerBaseUrl(serverURL)
	}

	if connector.pardotAdapter != nil {
		connector.pardotAdapter.SetUnitTestMockServerBaseUrl(serverURL)
	}

	return connector, nil
}

func compositeRequestBodyCondition(expectedSoql string) mockcond.CustomCondition {
	return func(_ http.ResponseWriter, r *http.Request) bool {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return false
		}

		_ = r.Body.Close()
		r.Body = io.NopCloser(bytes.NewReader(body))

		var request struct {
			AllOrNone        *bool `json:"allOrNone"`
			CompositeRequest []struct {
				ReferenceID string `json:"referenceId"`
				Method      string `json:"method"`
				URL         string `json:"url"`
			} `json:"compositeRequest"`
		}

		if err := json.Unmarshal(body, &request); err != nil {
			return false
		}

		if request.AllOrNone == nil || *request.AllOrNone || len(request.CompositeRequest) != 1 {
			return false
		}

		compositeRequest := request.CompositeRequest[0]

		url, err := urlbuilder.New(compositeRequest.URL)
		if err != nil {
			return false
		}

		if compositeRequest.ReferenceID != "request_with_long_url" ||
			compositeRequest.Method != http.MethodGet {
			return false
		}

		actual, ok := url.GetFirstQueryParam("q")
		if !ok {
			return false
		}

		result := crmcore.CompareSoqlQuery(actual, expectedSoql)

		return result.OK
	}
}
