package readhelper

import (
	"testing"
	"time"
)

// TestPairedDateWindow checks that only the missing dates are filled in.
func TestPairedDateWindow(t *testing.T) { //nolint:funlen
	t.Parallel()

	fixedSince := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	fixedUntil := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	epoch := time.Unix(0, 0).UTC()

	tests := []struct {
		name                    string
		since, until            time.Time
		wantSince               time.Time
		wantUntilDefaultedToNow bool
	}{
		{
			name:      "both set — pass through unchanged",
			since:     fixedSince,
			until:     fixedUntil,
			wantSince: fixedSince,
		},
		{
			name:                    "only Since set — Until defaults to now (platform backfill shape)",
			since:                   fixedSince,
			until:                   time.Time{},
			wantSince:               fixedSince,
			wantUntilDefaultedToNow: true,
		},
		{
			name:      "only Until set — Since defaults to epoch",
			since:     time.Time{},
			until:     fixedUntil,
			wantSince: epoch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			before := time.Now().UTC()
			gotSince, gotUntil := PairedDateWindow(tt.since, tt.until)
			after := time.Now().UTC()

			if !gotSince.Equal(tt.wantSince) {
				t.Errorf("since = %v, want %v", gotSince, tt.wantSince)
			}

			if gotUntil.IsZero() {
				t.Fatal("until should never be zero after PairedDateWindow")
			}

			if tt.wantUntilDefaultedToNow {
				if gotUntil.Before(before) || gotUntil.After(after) {
					t.Errorf("until = %v, want time.Now()-ish (between %v and %v)",
						gotUntil, before, after)
				}
			} else if !tt.until.IsZero() && !gotUntil.Equal(tt.until) {
				t.Errorf("until = %v, want %v (unchanged)", gotUntil, tt.until)
			}
		})
	}
}
