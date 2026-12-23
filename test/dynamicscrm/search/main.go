package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/providers/dynamicscrm"
	connTest "github.com/amp-labs/connectors/test/dynamicscrm"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
)

// Values of a contact and a case that exist in the test environment.
// The contact ("Heriberto Nathan") is the customer of 2 cases and the primary contact of 1 more.
const (
	contactID     = "cdcfa450-cb0c-ea11-a813-000d3a1b1223"
	contactEmail  = "heriberto@northwindtraders.com"
	contactPhone  = "614-555-0123"
	contactMobile = "614-555-0124"
	caseID        = "c3fe1e2b-76f9-f111-a2d0-000d3a33c587"
	caseNumber    = "CAS-01000-D8R8R6"
)

func main() {
	// Handle Ctrl-C gracefully.
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	// Set up slog logging.
	utils.SetupLogging()

	conn := connTest.GetMSDynamics365CRMConnector(ctx)

	contactFields := connectors.Fields("contactid", "fullname", "emailaddress1", "telephone1", "mobilephone")
	caseFields := connectors.Fields("incidentid", "ticketnumber", "title", "_customerid_value", "_primarycontactid_value")

	slog.Info("Searching contact by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("contactid", contactID),
	})

	slog.Info("Searching contact by email...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("emailaddress1", contactEmail),
	})

	slog.Info("Searching contact by phone...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("telephone1", contactPhone),
	})

	slog.Info("Searching contact by mobile phone...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter:     equals("mobilephone", contactMobile),
	})

	slog.Info("Searching case by id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "incidents",
		Fields:     caseFields,
		Filter:     equals("incidentid", caseID),
	})

	slog.Info("Searching case by case number...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "incidents",
		Fields:     caseFields,
		Filter:     equals("ticketnumber", caseNumber),
	})

	slog.Info("Searching cases by customer id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "incidents",
		Fields:     caseFields,
		Filter:     equals("_customerid_value", contactID),
		Limit:      1,
	})

	slog.Info("Searching cases by primary contact id...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "incidents",
		Fields:     caseFields,
		Filter:     equals("_primarycontactid_value", contactID),
	})

	slog.Info("Searching contacts by email and state...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "contacts",
		Fields:     contactFields,
		Filter: connectors.SearchFilter{
			FieldFilters: []common.FieldFilter{
				{FieldName: "emailaddress1", Operator: common.FilterOperatorEQ, Value: contactEmail},
				{FieldName: "statecode", Operator: common.FilterOperatorEQ, Value: 0},
			},
		},
	})

	slog.Info("Searching cases of a contact by raw filter...")
	testscenario.SearchThroughPages(ctx, conn, connectors.SearchParams{
		ObjectName: "incidents",
		Fields:     caseFields,
		RawFilter: &common.RawFilter{
			Type:   dynamicscrm.RawFilterTypeOData,
			Filter: "_customerid_value eq " + contactID + " or _primarycontactid_value eq " + contactID,
		},
	})
}

func equals(fieldName string, value any) connectors.SearchFilter {
	return connectors.SearchFilter{
		FieldFilters: []common.FieldFilter{
			{
				FieldName: fieldName,
				Operator:  common.FilterOperatorEQ,
				Value:     value,
			},
		},
	}
}
