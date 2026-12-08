package hubspot

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amp-labs/connectors/common"
)

var campaignContactTypes = []string{"contactFirstTouch", "contactLastTouch", "influencedContacts"}

// TestLookupMarketingCampaignContactsRequestsAndAssociations follows a page of campaigns through the
// contacts lookup: one report request per campaign and contact type, a batch read (50 contacts per
// request) of every contact the reports list, and one association per contact on its campaign.
// Each contact is listed under a single campaign and contact type, because a contact listed under
// several is attached to only one of them.
func TestLookupMarketingCampaignContactsRequestsAndAssociations(t *testing.T) {
	t.Parallel()

	const (
		campaignOne   = "00000000-0000-0000-0000-000000000001"
		campaignTwo   = "00000000-0000-0000-0000-000000000002"
		campaignThree = "00000000-0000-0000-0000-000000000003"
		campaignFour  = "00000000-0000-0000-0000-000000000004"
	)

	campaigns := []string{campaignOne, campaignTwo, campaignThree, campaignFour}

	// The contact identifiers each report lists, by campaign and contact type.
	reports := map[string]map[string][]string{
		campaignOne: {
			"contactFirstTouch":  {"101"},
			"contactLastTouch":   {"102"},
			"influencedContacts": {"103", "104"},
		},
		campaignTwo: {
			"contactLastTouch":   {"201"},
			"influencedContacts": {"202"},
		},
		// No contacts, so the campaign gets no associations.
		campaignThree: {},
		// More contacts than one batch read request takes, so they are read in two requests.
		campaignFour: {
			"influencedContacts": contactIDRange(4000, 60),
		},
	}

	server := newCampaignContactsServer(t, campaigns, reports)
	defer server.Close()

	connector, err := constructTestConnector(server.URL)
	if err != nil {
		t.Fatalf("failed to construct connector: %v", err)
	}

	got, err := connector.lookupMarketingCampaignContacts(t.Context(), campaigns)
	if err != nil {
		t.Fatalf("lookup failed: %v", err)
	}

	server.mutex.Lock()
	defer server.mutex.Unlock()

	var (
		wantReportPaths []string
		wantContactIDs  []string
		want            = map[string][]common.Association{}
	)

	for _, campaign := range campaigns {
		for _, contactType := range campaignContactTypes {
			wantReportPaths = append(wantReportPaths, campaignReportPath(campaign, contactType))

			for _, contactID := range reports[campaign][contactType] {
				wantContactIDs = append(wantContactIDs, contactID)
				want[campaign] = append(want[campaign], common.Association{
					ObjectId:                    contactID,
					Raw:                         contactRecord(contactID),
					ProviderAssociationMetadata: map[string]any{"associationType": contactType},
				})
			}
		}
	}

	if !slices.Equal(sorted(server.reportPaths), sorted(wantReportPaths)) {
		t.Errorf("report requests = %v, want each of %v once", server.reportPaths, wantReportPaths)
	}

	if !slices.Equal(sorted(server.batchReadIDs), sorted(wantContactIDs)) {
		t.Errorf("batch read contacts = %v, want each of %v once", server.batchReadIDs, wantContactIDs)
	}

	if len(server.batchReadSizes) != 2 || slices.Max(server.batchReadSizes) > 50 {
		t.Errorf("batch read request sizes = %v, want 2 requests of at most 50 contacts", server.batchReadSizes)
	}

	if len(server.otherRequests) != 0 {
		t.Errorf("unexpected requests: %v", server.otherRequests)
	}

	if !reflect.DeepEqual(sortAssociations(got), sortAssociations(want)) {
		t.Errorf("associations = %v\nwant %v", got, want)
	}
}

// campaignContactsServer is a fake HubSpot that answers campaign contact reports and contact batch
// reads, and records every request it receives.
type campaignContactsServer struct {
	*httptest.Server

	mutex          sync.Mutex
	reportPaths    []string
	batchReadIDs   []string
	batchReadSizes []int
	otherRequests  []string
}

func newCampaignContactsServer(
	t *testing.T, campaigns []string, reports map[string]map[string][]string,
) *campaignContactsServer {
	t.Helper()

	reportResults := make(map[string][]string)

	for _, campaign := range campaigns {
		for _, contactType := range campaignContactTypes {
			reportResults[campaignReportPath(campaign, contactType)] = reports[campaign][contactType]
		}
	}

	server := &campaignContactsServer{}
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.mutex.Lock()
		defer server.mutex.Unlock()

		w.Header().Set("Content-Type", "application/json")

		contactIDs, isReport := reportResults[r.URL.Path]

		switch {
		case r.Method == http.MethodGet && isReport:
			server.reportPaths = append(server.reportPaths, r.URL.Path)
			writeJSON(t, w, reportResponse(contactIDs))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/objects/2026-03/contacts/batch/read":
			server.answerBatchRead(t, w, r)
		default:
			server.otherRequests = append(server.otherRequests, r.Method+" "+r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	return server
}

// answerBatchRead returns a contact record for every identifier in the batch read request.
func (s *campaignContactsServer) answerBatchRead(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()

	var payload struct {
		Inputs []struct {
			ID string `json:"id"`
		} `json:"inputs"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		t.Errorf("decoding batch read payload: %v", err)
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	s.batchReadSizes = append(s.batchReadSizes, len(payload.Inputs))

	results := make([]map[string]any, 0, len(payload.Inputs))
	for _, input := range payload.Inputs {
		s.batchReadIDs = append(s.batchReadIDs, input.ID)
		results = append(results, contactRecord(input.ID))
	}

	writeJSON(t, w, map[string]any{"status": "COMPLETE", "results": results})
}

func campaignReportPath(campaign, contactType string) string {
	return "/marketing/campaigns/2026-03/" + campaign + "/reports/contacts/" + contactType
}

func reportResponse(contactIDs []string) map[string]any {
	results := make([]map[string]any, len(contactIDs))
	for index, contactID := range contactIDs {
		results[index] = map[string]any{"id": contactID}
	}

	return map[string]any{"results": results}
}

// contactRecord is the contact the fake batch read returns, which is also the raw association data.
func contactRecord(contactID string) map[string]any {
	return map[string]any{
		"id":         contactID,
		"archived":   false,
		"properties": map[string]any{"email": contactID + "@example.com"},
	}
}

func contactIDRange(first, count int) []string {
	contactIDs := make([]string, count)
	for index := range contactIDs {
		contactIDs[index] = strconv.Itoa(first + index)
	}

	return contactIDs
}

func writeJSON(t *testing.T, w http.ResponseWriter, body any) {
	t.Helper()

	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("encoding response: %v", err)
	}
}

func sorted(values []string) []string {
	return slices.Sorted(slices.Values(values))
}

// sortAssociations orders each campaign's associations by contact, since the order of batch read
// results is not part of the lookup's contract.
func sortAssociations(associations map[string][]common.Association) map[string][]common.Association {
	result := make(map[string][]common.Association, len(associations))

	for campaign, list := range associations {
		result[campaign] = slices.SortedFunc(slices.Values(list), func(a, b common.Association) int {
			return cmp.Compare(a.ObjectId, b.ObjectId)
		})
	}

	return result
}

// TestLookupMarketingCampaignContactsBoundsConcurrency checks that reading contacts for a page of
// campaigns makes every report call (3 per campaign) while keeping no more than DoBatch's limit in
// flight. HubSpot allows an OAuth app 110 calls per 10 seconds per account, and a page of 100
// campaigns needs 300 calls.
func TestLookupMarketingCampaignContactsBoundsConcurrency(t *testing.T) {
	t.Parallel()

	const campaigns = 20

	var (
		inFlight    atomic.Int64
		maxInFlight atomic.Int64
		reportCalls atomic.Int64
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if strings.Contains(r.URL.Path, "/reports/contacts/") {
			current := inFlight.Add(1)
			defer inFlight.Add(-1)

			for {
				seen := maxInFlight.Load()
				if current <= seen || maxInFlight.CompareAndSwap(seen, current) {
					break
				}
			}

			reportCalls.Add(1)
			time.Sleep(10 * time.Millisecond)
		}

		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	connector, err := constructTestConnector(server.URL)
	if err != nil {
		t.Fatalf("failed to construct connector: %v", err)
	}

	identifiers := make([]string, campaigns)
	for index := range identifiers {
		identifiers[index] = fmt.Sprintf("00000000-0000-0000-0000-%012d", index)
	}

	if _, err := connector.lookupMarketingCampaignContacts(t.Context(), identifiers); err != nil {
		t.Fatalf("lookup failed: %v", err)
	}

	if got, want := reportCalls.Load(), int64(3*campaigns); got != want {
		t.Errorf("report calls = %d, want %d", got, want)
	}

	if got := maxInFlight.Load(); got > common.DefaultBatchConcurrency {
		t.Errorf("max report calls in flight = %d, want at most %d", got, common.DefaultBatchConcurrency)
	}
}
