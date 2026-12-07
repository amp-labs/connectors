package providers

import "testing"

// Region defaults to US when the connection doesn't supply one.
// ReadInfo skips substitution when called with no variables at all, so the
// default cases pass an unrelated variable, as a real connection would.
func TestCustomerIORegionBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		provider Provider
		vars     []string
		baseURL  string
	}{
		{
			name:     "App API defaults to US",
			provider: CustomerJourneysApp,
			vars:     []string{"workspace", "unused"},
			baseURL:  "https://api.customer.io",
		},
		{
			name:     "App API explicit US",
			provider: CustomerJourneysApp,
			vars:     []string{"region", "api"},
			baseURL:  "https://api.customer.io",
		},
		{
			name:     "App API EU",
			provider: CustomerJourneysApp,
			vars:     []string{"region", "api-eu"},
			baseURL:  "https://api-eu.customer.io",
		},
		{
			name:     "Track API defaults to US",
			provider: CustomerJourneysTrack,
			vars:     []string{"workspace", "unused"},
			baseURL:  "https://track.customer.io",
		},
		{
			name:     "Track API EU",
			provider: CustomerJourneysTrack,
			vars:     []string{"region", "track-eu"},
			baseURL:  "https://track-eu.customer.io",
		},
		{
			name:     "Data Pipelines defaults to US",
			provider: CustomerDataPipelines,
			vars:     []string{"workspace", "unused"},
			baseURL:  "https://cdp.customer.io/v1",
		},
		{
			name:     "Data Pipelines EU",
			provider: CustomerDataPipelines,
			vars:     []string{"region", "cdp-eu"},
			baseURL:  "https://cdp-eu.customer.io/v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			info, err := ReadInfo(tt.provider, createCatalogVars(tt.vars...)...)
			if err != nil {
				t.Fatalf("ReadInfo() error: %v", err)
			}

			if info.BaseURL != tt.baseURL {
				t.Errorf("BaseURL = %q, want %q", info.BaseURL, tt.baseURL)
			}
		})
	}
}
