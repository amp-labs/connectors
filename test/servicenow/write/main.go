package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/datautils"
	ServiceNow "github.com/amp-labs/connectors/providers/servicenow"
	"github.com/amp-labs/connectors/test/servicenow"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
	}
}

func run() error {
	ctx := context.Background()
	conn := servicenow.GetServiceNowConnector(ctx)

	// Run every test even when one fails: an instance may lack a plugin (leads,
	// cases) or an API in the app's auth scope, and the rest are still worth running.
	return errors.Join(
		testCreateLead(ctx, conn),
		testUpdateLead(ctx, conn),
		testCreateCase(ctx, conn),
		testCreateContact(ctx, conn),
		testUpdateRecord(ctx, conn, "contact", map[string]any{"title": "Operations Manager"}),
		testUpdateRecord(ctx, conn, "consumer", map[string]any{"title": "Premium Customer"}),
	)
}

func testCreateLead(ctx context.Context, conn *ServiceNow.Connector) error {
	params := common.WriteParams{
		ObjectName: "lead",
		RecordData: map[string]any{
			"short_description": "Interested in premium plan",
			"state":             "1",
			"company":           "Withampersand",
			"first_name":        "Mohammed",
			"last_name":         "Salah",
		},
	}

	res, err := conn.Write(ctx, params)
	if err != nil {
		fmt.Println("ERR: ", err)
		return err
	}

	// Print the results
	jsonStr, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	_, _ = os.Stdout.Write(jsonStr)
	_, _ = os.Stdout.WriteString("\n")

	return nil
}

func testUpdateLead(ctx context.Context, conn *ServiceNow.Connector) error {
	// Fetch a real lead id from the instance rather than hardcoding one, so the
	// update targets an existing record.
	read, err := conn.Read(ctx, common.ReadParams{
		ObjectName: "lead",
		Fields:     datautils.NewStringSet("sys_id"),
	})
	if err != nil {
		return fmt.Errorf("reading a lead to update: %w", err)
	}

	if len(read.Data) == 0 {
		return fmt.Errorf("no lead found to update")
	}

	recordID, _ := read.Data[0].Fields["sys_id"].(string)

	params := common.WriteParams{
		ObjectName: "lead",
		RecordId:   recordID,
		RecordData: map[string]any{
			"company": "Ampersand",
		},
	}

	res, err := conn.Write(ctx, params)
	if err != nil {
		slog.Error(err.Error())
	}

	// Print the results
	jsonStr, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	_, _ = os.Stdout.Write(jsonStr)
	_, _ = os.Stdout.WriteString("\n")

	return nil
}

func testCreateCase(ctx context.Context, conn *ServiceNow.Connector) error {
	params := common.WriteParams{
		ObjectName: "case",
		RecordData: map[string]any{
			"short_description": "Customer reported a billing discrepancy",
			"priority":          "2",
		},
	}

	res, err := conn.Write(ctx, params)
	if err != nil {
		slog.Error(err.Error())
	}

	// Print the results
	jsonStr, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	_, _ = os.Stdout.Write(jsonStr)
	_, _ = os.Stdout.WriteString("\n")

	return nil
}

func testCreateContact(ctx context.Context, conn *ServiceNow.Connector) error {
	params := common.WriteParams{
		ObjectName: "contact",
		RecordData: map[string]any{
			"active":       true,
			"agent_status": "On break",
			"city":         "Liverpool",
			"company":      "Withampersand",
			"email":        "ywnwa@lfc.com",
			"first_name":   "Mohammed",
			"last_name":    "Salah",
			"phone":        "+17689673546",
			"gender":       "male",
		},
	}

	res, err := conn.Write(ctx, params)
	if err != nil {
		slog.Error(err.Error())
	}

	// Print the results
	jsonStr, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	_, _ = os.Stdout.Write(jsonStr)
	_, _ = os.Stdout.WriteString("\n")

	return nil
}

// testUpdateRecord updates the first record of the object. Contact and consumer
// have no update in their dedicated APIs, so the connector sends these through the
// Table API; the response is the updated record.
func testUpdateRecord(
	ctx context.Context, conn *ServiceNow.Connector, objectName string, changes map[string]any,
) error {
	// Fetch a real id from the instance rather than hardcoding one, so the update
	// targets an existing record.
	read, err := conn.Read(ctx, common.ReadParams{
		ObjectName: objectName,
		Fields:     datautils.NewStringSet("sys_id"),
	})
	if err != nil {
		return fmt.Errorf("reading a %s to update: %w", objectName, err)
	}

	if len(read.Data) == 0 {
		return fmt.Errorf("no %s found to update", objectName) //nolint: err113
	}

	recordID, _ := read.Data[0].Fields["sys_id"].(string)

	res, err := conn.Write(ctx, common.WriteParams{
		ObjectName: objectName,
		RecordId:   recordID,
		RecordData: changes,
	})
	if err != nil {
		return fmt.Errorf("updating %s %s: %w", objectName, recordID, err)
	}

	// Print the results
	jsonStr, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}

	_, _ = os.Stdout.Write(jsonStr)
	_, _ = os.Stdout.WriteString("\n")

	return nil
}
