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

	// Contacts per report page. Zero puts a whole report on one page.
	reportPageSize int
	// Contacts the batch read reports as not found, as for contacts deleted since a report listed them.
	missingContacts map[string]bool
	// Contacts the batch read returns under another identifier, as for merged contacts.
	renamedContacts map[string]string
	// How long each batch read takes to answer.
	batchReadDelay time.Duration

	batchReadsInFlight    atomic.Int64
	maxBatchReadsInFlight atomic.Int64

	mutex          sync.Mutex
	reportPaths    []string
	batchReadIDs   []string
	batchReadSizes []int
	// The contact identifiers of each batch read request, in the order the request listed them.
	batchReadRequests [][]string
	otherRequests     []string
}

func newCampaignContactsServer(
	t *testing.T, campaigns []string, reports map[string]map[string][]string,
	options ...func(*campaignContactsServer),
) *campaignContactsServer {
	t.Helper()

	reportResults := make(map[string][]string)

	for _, campaign := range campaigns {
		for _, contactType := range campaignContactTypes {
			reportResults[campaignReportPath(campaign, contactType)] = reports[campaign][contactType]
		}
	}

	server := &campaignContactsServer{}
	for _, option := range options {
		option(server)
	}

	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		contactIDs, isReport := reportResults[r.URL.Path]

		switch {
		case r.Method == http.MethodGet && isReport:
			server.answerReport(t, w, r, contactIDs)
		case r.Method == http.MethodPost && r.URL.Path == "/crm/objects/2026-03/contacts/batch/read":
			server.answerBatchRead(t, w, r)
		default:
			server.mutex.Lock()
			server.otherRequests = append(server.otherRequests, r.Method+" "+r.URL.String())
			server.mutex.Unlock()
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	return server
}

// answerReport returns the page of a report's contacts that the request's cursor points at, and the
// cursor of the next page when there is one. The cursor is the offset of the page's first contact.
func (s *campaignContactsServer) answerReport(
	t *testing.T, w http.ResponseWriter, r *http.Request, contactIDs []string,
) {
	t.Helper()

	s.mutex.Lock()
	s.reportPaths = append(s.reportPaths, r.URL.Path)
	s.mutex.Unlock()

	if s.reportPageSize == 0 {
		writeJSON(t, w, reportResponse(contactIDs))

		return
	}

	first := 0

	if after := r.URL.Query().Get("after"); after != "" {
		offset, err := strconv.Atoi(after)
		if err != nil {
			t.Errorf("report cursor %q is not an offset: %v", after, err)
		}

		first = offset
	}

	last := min(first+s.reportPageSize, len(contactIDs))
	response := reportResponse(contactIDs[first:last])

	if last < len(contactIDs) {
		response["paging"] = map[string]any{"next": map[string]any{"after": strconv.Itoa(last)}}
	}

	writeJSON(t, w, response)
}

// answerBatchRead returns a contact record for every identifier in the batch read request, and a
// not-found error for the missing ones.
func (s *campaignContactsServer) answerBatchRead(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()

	inFlight := s.batchReadsInFlight.Add(1)
	defer s.batchReadsInFlight.Add(-1)

	for {
		seen := s.maxBatchReadsInFlight.Load()
		if inFlight <= seen || s.maxBatchReadsInFlight.CompareAndSwap(seen, inFlight) {
			break
		}
	}

	time.Sleep(s.batchReadDelay)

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

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.batchReadSizes = append(s.batchReadSizes, len(payload.Inputs))

	requestIDs := make([]string, 0, len(payload.Inputs))
	for _, input := range payload.Inputs {
		requestIDs = append(requestIDs, input.ID)
	}

	s.batchReadRequests = append(s.batchReadRequests, requestIDs)

	results := make([]map[string]any, 0, len(payload.Inputs))
	missing := make([]string, 0)

	for _, input := range payload.Inputs {
		s.batchReadIDs = append(s.batchReadIDs, input.ID)

		switch {
		case s.missingContacts[input.ID]:
			missing = append(missing, input.ID)
		case s.renamedContacts[input.ID] != "":
			results = append(results, contactRecord(s.renamedContacts[input.ID]))
		default:
			results = append(results, contactRecord(input.ID))
		}
	}

	if len(missing) == 0 {
		writeJSON(t, w, map[string]any{"status": "COMPLETE", "results": results})

		return
	}

	// HubSpot answers a batch read with missing inputs with a 207 and an OBJECT_NOT_FOUND error.
	w.WriteHeader(http.StatusMultiStatus)
	writeJSON(t, w, map[string]any{
		"status":  "COMPLETE",
		"results": results,
		"errors": []map[string]any{{
			"status":   "error",
			"category": "OBJECT_NOT_FOUND",
			"message":  "Could not get some CONTACT objects, they may be deleted or not exist. Check that ids are valid.",
			"context":  map[string]any{"ids": missing},
		}},
		"numErrors": 1,
	})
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

// TestLookupMarketingCampaignContactsAssociatesContactWithEveryCampaign checks that a contact listed
// under several campaigns is associated with each of them, and that a contact listed under several
// contact types of one campaign gets one association, with the first of those types.
func TestLookupMarketingCampaignContactsAssociatesContactWithEveryCampaign(t *testing.T) {
	t.Parallel()

	const (
		webinar    = "00000000-0000-0000-0000-000000000001"
		newsletter = "00000000-0000-0000-0000-000000000002"
	)

	campaigns := []string{webinar, newsletter}
	reports := map[string]map[string][]string{
		webinar: {
			"contactFirstTouch":  {"1"},
			"contactLastTouch":   {"1", "2"},
			"influencedContacts": {"3"},
		},
		newsletter: {
			"contactLastTouch":   {"3"},
			"influencedContacts": {"1"},
		},
	}

	server := newCampaignContactsServer(t, campaigns, reports)
	defer server.Close()

	got := lookupCampaignContacts(t, server, campaigns)

	assertCampaignAssociations(t, got, map[string][]common.Association{
		webinar: {
			campaignContactAssociation("1", "contactFirstTouch"),
			campaignContactAssociation("2", "contactLastTouch"),
			campaignContactAssociation("3", "influencedContacts"),
		},
		newsletter: {
			campaignContactAssociation("1", "influencedContacts"),
			campaignContactAssociation("3", "contactLastTouch"),
		},
	})

	server.mutex.Lock()
	defer server.mutex.Unlock()

	if !slices.Equal(sorted(server.batchReadIDs), []string{"1", "2", "3"}) {
		t.Errorf("batch read contacts = %v, want each of 1, 2 and 3 once", server.batchReadIDs)
	}
}

// TestLookupMarketingCampaignContactsReadsEveryReportPage checks that every page of a report is read,
// following the cursor each page returns.
func TestLookupMarketingCampaignContactsReadsEveryReportPage(t *testing.T) {
	t.Parallel()

	const webinar = "00000000-0000-0000-0000-000000000001"

	campaigns := []string{webinar}
	reports := map[string]map[string][]string{
		webinar: {
			"contactFirstTouch":  {"1"},
			"influencedContacts": {"2", "3", "4", "5", "6"},
		},
	}

	server := newCampaignContactsServer(t, campaigns, reports, func(server *campaignContactsServer) {
		server.reportPageSize = 2
	})
	defer server.Close()

	got := lookupCampaignContacts(t, server, campaigns)

	assertCampaignAssociations(t, got, map[string][]common.Association{
		webinar: {
			campaignContactAssociation("1", "contactFirstTouch"),
			campaignContactAssociation("2", "influencedContacts"),
			campaignContactAssociation("3", "influencedContacts"),
			campaignContactAssociation("4", "influencedContacts"),
			campaignContactAssociation("5", "influencedContacts"),
			campaignContactAssociation("6", "influencedContacts"),
		},
	})

	server.mutex.Lock()
	defer server.mutex.Unlock()

	influencedPath := campaignReportPath(webinar, "influencedContacts")
	if pages := countOf(server.reportPaths, influencedPath); pages != 3 {
		t.Errorf("influenced contacts report pages read = %d, want 3", pages)
	}

	if len(server.reportPaths) != 5 {
		t.Errorf("report requests = %v, want 5 (3 pages of influenced contacts, 1 of each other type)",
			server.reportPaths)
	}
}

// TestLookupMarketingCampaignContactsSkipsContactsItCannotAttach checks that a contact the batch read
// reports as not found, or returns under an identifier no report listed, is left out rather than
// failing the lookup or being attached to no campaign.
func TestLookupMarketingCampaignContactsSkipsContactsItCannotAttach(t *testing.T) {
	t.Parallel()

	const webinar = "00000000-0000-0000-0000-000000000001"

	campaigns := []string{webinar}
	reports := map[string]map[string][]string{
		webinar: {
			"influencedContacts": {"1", "2", "3"},
		},
	}

	server := newCampaignContactsServer(t, campaigns, reports, func(server *campaignContactsServer) {
		server.missingContacts = map[string]bool{"2": true}
		server.renamedContacts = map[string]string{"3": "30"}
	})
	defer server.Close()

	got := lookupCampaignContacts(t, server, campaigns)

	assertCampaignAssociations(t, got, map[string][]common.Association{
		webinar: {
			campaignContactAssociation("1", "influencedContacts"),
		},
	})
}

// TestLookupMarketingCampaignContactsBoundsBatchReadConcurrency checks that the contact batch reads
// keep no more than DoBatch's limit in flight. 600 contacts take 12 batch read requests.
func TestLookupMarketingCampaignContactsBoundsBatchReadConcurrency(t *testing.T) {
	t.Parallel()

	const webinar = "00000000-0000-0000-0000-000000000001"

	campaigns := []string{webinar}
	reports := map[string]map[string][]string{
		webinar: {
			"influencedContacts": contactIDRange(1, 600),
		},
	}

	server := newCampaignContactsServer(t, campaigns, reports, func(server *campaignContactsServer) {
		server.batchReadDelay = 10 * time.Millisecond
	})
	defer server.Close()

	got := lookupCampaignContacts(t, server, campaigns)

	if associations := len(got[webinar]); associations != 600 {
		t.Errorf("associations = %d, want 600", associations)
	}

	server.mutex.Lock()
	defer server.mutex.Unlock()

	if len(server.batchReadSizes) != 12 {
		t.Errorf("batch read requests = %d, want 12", len(server.batchReadSizes))
	}

	if maxInFlight := server.maxBatchReadsInFlight.Load(); maxInFlight > common.DefaultBatchConcurrency {
		t.Errorf("max batch reads in flight = %d, want at most %d", maxInFlight, common.DefaultBatchConcurrency)
	}
}

// TestLookupMarketingCampaignContactsSendsTheSameBatchReads checks that the contact batch reads
// list the contacts in sorted order, so a retried read sends identical requests and can reuse the
// responses saved for them.
func TestLookupMarketingCampaignContactsSendsTheSameBatchReads(t *testing.T) {
	t.Parallel()

	const (
		webinar = "00000000-0000-0000-0000-000000000001"
		ebook   = "00000000-0000-0000-0000-000000000002"
	)

	tests := []struct {
		name      string
		campaigns []string
		reports   map[string]map[string][]string
		want      [][]string // the contacts of each batch read request, ordered by first contact
	}{
		{
			name:      "contacts of one report are read in sorted order, 50 per request",
			campaigns: []string{webinar},
			reports: map[string]map[string][]string{
				webinar: {"influencedContacts": contactIDRange(1, 120)},
			},
			want: slices.Collect(slices.Chunk(sorted(contactIDRange(1, 120)), 50)),
		},
		{
			name:      "contacts listed by several reports and campaigns are read once, in sorted order",
			campaigns: []string{webinar, ebook},
			reports: map[string]map[string][]string{
				webinar: {
					"contactFirstTouch":  contactIDRange(1, 40),
					"influencedContacts": contactIDRange(21, 40),
				},
				ebook: {"contactLastTouch": contactIDRange(51, 30)},
			},
			want: slices.Collect(slices.Chunk(sorted(contactIDRange(1, 80)), 50)),
		},
	}

	var waitGroup sync.WaitGroup

	for _, testCase := range tests {
		waitGroup.Go(func() {
			server := newCampaignContactsServer(t, testCase.campaigns, testCase.reports)
			defer server.Close()

			connector, err := constructTestConnector(server.URL)
			if err != nil {
				t.Errorf("%s: constructing connector: %v", testCase.name, err)

				return
			}

			if _, err := connector.lookupMarketingCampaignContacts(t.Context(), testCase.campaigns); err != nil {
				t.Errorf("%s: lookup: %v", testCase.name, err)

				return
			}

			server.mutex.Lock()
			got := slices.Clone(server.batchReadRequests)
			server.mutex.Unlock()

			// Requests run concurrently, so they arrive in any order.
			slices.SortFunc(got, func(left, right []string) int {
				return strings.Compare(left[0], right[0])
			})

			if !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("%s: batch read requests = %v\nwant %v", testCase.name, got, testCase.want)
			}
		})
	}

	waitGroup.Wait()
}

func lookupCampaignContacts(
	t *testing.T, server *campaignContactsServer, campaigns []string,
) map[string][]common.Association {
	t.Helper()

	connector, err := constructTestConnector(server.URL)
	if err != nil {
		t.Fatalf("failed to construct connector: %v", err)
	}

	got, err := connector.lookupMarketingCampaignContacts(t.Context(), campaigns)
	if err != nil {
		t.Fatalf("lookup failed: %v", err)
	}

	return got
}

func campaignContactAssociation(contactID, contactType string) common.Association {
	return common.Association{
		ObjectId:                    contactID,
		Raw:                         contactRecord(contactID),
		ProviderAssociationMetadata: map[string]any{"associationType": contactType},
	}
}

func assertCampaignAssociations(t *testing.T, got, want map[string][]common.Association) {
	t.Helper()

	if !reflect.DeepEqual(sortAssociations(got), sortAssociations(want)) {
		t.Errorf("associations = %v\nwant %v", got, want)
	}
}

func countOf(values []string, value string) int {
	count := 0

	for _, candidate := range values {
		if candidate == value {
			count++
		}
	}

	return count
}
