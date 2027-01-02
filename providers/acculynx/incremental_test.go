package acculynx

import (
	"testing"
	"time"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
)

// TestApplyJobsIncrementalFilter_OnlySinceSet is the regression test for the
// production HTTP 400 caused by sending startDate without endDate. The bug
// shipped because no unit or live test exercised the platform's backfill
// param shape (Since set, Until zero).
func TestApplyJobsIncrementalFilter_OnlySinceSet(t *testing.T) {
	t.Parallel()

	u, err := urlbuilder.New("https://api.acculynx.com", "/api/v2/jobs")
	if err != nil {
		t.Fatalf("urlbuilder: %v", err)
	}

	params := common.ReadParams{
		ObjectName: "jobs",
		Since:      time.Date(2026, 5, 26, 0, 0, 0, 0, time.UTC),
		// Until is intentionally zero — matches platform backfill shape.
	}

	applyJobsIncrementalFilter(u, params)

	assertQueryParam(t, u, "dateFilterType", "ModifiedDate")
	assertQueryParam(t, u, "startDate", "2026-05-26")
	// The endDate is a year from now, not today, so a read that runs for over
	// a day doesn't miss jobs.
	got, ok := u.GetFirstQueryParam("endDate")
	if !ok {
		t.Fatal("endDate is missing")
	}

	end, err := time.Parse(time.DateOnly, got)
	if err != nil {
		t.Fatalf("endDate %q: %v", got, err)
	}

	if earliest := time.Now().UTC().AddDate(0, 0, 363); end.Before(earliest) {
		t.Errorf("endDate = %s, want about a year from now", got)
	}
}

// TestApplyJobsIncrementalFilter_UntilSet checks that a read's own Until is
// used as the endDate.
func TestApplyJobsIncrementalFilter_UntilSet(t *testing.T) {
	t.Parallel()

	u, err := urlbuilder.New("https://api.acculynx.com", "/api/v2/jobs")
	if err != nil {
		t.Fatalf("urlbuilder: %v", err)
	}

	params := common.ReadParams{
		ObjectName: "jobs",
		Since:      time.Date(2026, 5, 26, 0, 0, 0, 0, time.UTC),
		Until:      time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	}

	applyJobsIncrementalFilter(u, params)

	assertQueryParam(t, u, "startDate", "2026-05-26")
	assertQueryParam(t, u, "endDate", "2026-06-30")
}

// TestApplyHistoryDateWindow_OnlySinceSet mirrors the jobs regression test for
// /jobs/{id}/history. Same code pattern as applyJobsIncrementalFilter, same
// defensive defaulting required.
func TestApplyHistoryDateWindow_OnlySinceSet(t *testing.T) {
	t.Parallel()

	u, err := urlbuilder.New("https://api.acculynx.com", "/api/v2/jobs/some-id/history")
	if err != nil {
		t.Fatalf("urlbuilder: %v", err)
	}

	params := common.ReadParams{
		ObjectName: "jobs/history",
		Since:      time.Date(2026, 5, 26, 0, 0, 0, 0, time.UTC),
	}

	applyHistoryDateWindow(u, params)

	assertQueryParam(t, u, "startDate", "2026-05-26")
	assertQueryParamPresent(t, u, "endDate")
}

func assertQueryParam(t *testing.T, u *urlbuilder.URL, key, want string) {
	t.Helper()

	got, ok := u.GetFirstQueryParam(key)
	if !ok {
		t.Fatalf("query param %q missing; URL = %s", key, u.String())
	}

	if got != want {
		t.Errorf("query param %q = %q, want %q", key, got, want)
	}
}

func assertQueryParamPresent(t *testing.T, u *urlbuilder.URL, key string) {
	t.Helper()

	got, ok := u.GetFirstQueryParam(key)
	if !ok {
		t.Fatalf("query param %q missing; URL = %s", key, u.String())
	}

	if got == "" {
		t.Errorf("query param %q is present but empty; URL = %s", key, u.String())
	}
}
