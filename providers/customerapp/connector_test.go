package customerapp

import (
	"testing"

	"github.com/amp-labs/connectors/test/utils/mockutils"
)

func TestNewConnectorRegionBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		metadata map[string]string
		expected string
	}{
		{name: "No metadata defaults to US", metadata: nil, expected: "https://api.customer.io"},
		{name: "Metadata without region defaults to US", metadata: map[string]string{"other": "x"}, expected: "https://api.customer.io"},
		{name: "US region", metadata: map[string]string{"region": "api"}, expected: "https://api.customer.io"},
		{name: "EU region", metadata: map[string]string{"region": "api-eu"}, expected: "https://api-eu.customer.io"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn, err := NewConnector(
				WithAuthenticatedClient(mockutils.NewClient()),
				WithMetadata(tt.metadata),
			)
			if err != nil {
				t.Fatalf("NewConnector() error: %v", err)
			}

			if conn.BaseURL != tt.expected {
				t.Errorf("BaseURL = %q, want %q", conn.BaseURL, tt.expected)
			}
		})
	}
}
