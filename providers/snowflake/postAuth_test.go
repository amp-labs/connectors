package snowflake

import (
	"context"
	"testing"
)

func TestEnsureObjects_NoObjectsConfigured(t *testing.T) {
	t.Parallel()

	// Connection metadata with only connection settings and no objects, as for a
	// connection used only for proxy calls.
	objects, err := newSnowflakeObjects(map[string]string{
		"warehouse": "COMPUTE_WH",
		"database":  "CRM",
		"schema":    "PUBLIC",
		"role":      "READER",
	})
	if err != nil {
		t.Fatalf("newSnowflakeObjects() error = %v", err)
	}

	// The connector has no database handle, so EnsureObjects panics if it runs any SQL,
	// including creating the stream consumption table.
	connector := &Connector{objects: objects}

	got, err := connector.EnsureObjects(context.Background())
	if err != nil {
		t.Fatalf("EnsureObjects() error = %v", err)
	}

	if got != nil {
		t.Errorf("EnsureObjects() = %v, want nil", got)
	}
}
