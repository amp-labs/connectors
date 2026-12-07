package hubspot

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
)

// Reading a page of campaigns with contacts sends at most maxConcurrentCampaignContactFetches
// contact report requests at a time, and still requests every report.
func TestReadMarketingCampaignContactsConcurrencyLimit(t *testing.T) {
	t.Parallel()

	const (
		numCampaigns      = 10
		numContactReports = 3
		reportDelay       = 20 * time.Millisecond
	)

	var (
		inFlight    atomic.Int32
		maxInFlight atomic.Int32
		reportCalls atomic.Int32
	)

	campaigns := make([]string, numCampaigns)
	for index := range campaigns {
		campaigns[index] = fmt.Sprintf(`{"id":"00000000-0000-0000-0000-%012d","properties":{"hs_name":"c%d"}}`,
			index, index)
	}

	campaignsPage := `{"total":` + fmt.Sprint(numCampaigns) + `,"results":[` + strings.Join(campaigns, ",") + `]}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/marketing/campaigns/2026-03":
			_, _ = w.Write([]byte(campaignsPage))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/reports/contacts/"):
			current := inFlight.Add(1)
			defer inFlight.Add(-1)

			for {
				seen := maxInFlight.Load()
				if current <= seen || maxInFlight.CompareAndSwap(seen, current) {
					break
				}
			}

			reportCalls.Add(1)
			time.Sleep(reportDelay)

			_, _ = w.Write([]byte(`{"results":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	conn, err := constructTestConnector(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	result, err := conn.Read(t.Context(), common.ReadParams{
		ObjectName:        "marketing-campaigns",
		Fields:            connectors.Fields("hs_name"),
		AssociatedObjects: []string{"contacts"},
	})
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	if result.Rows != numCampaigns {
		t.Fatalf("expected %d rows, got %d", numCampaigns, result.Rows)
	}

	if got, want := reportCalls.Load(), int32(numCampaigns*numContactReports); got != want {
		t.Fatalf("expected %d contact report requests, got %d", want, got)
	}

	if got := maxInFlight.Load(); got > maxConcurrentCampaignContactFetches {
		t.Fatalf("expected at most %d contact report requests in flight, got %d",
			maxConcurrentCampaignContactFetches, got)
	}
}
