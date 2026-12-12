package xero

import (
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/components"
)

// recordIDFields names the field holding each object's ID. Xero records have no `id`;
// they name it after the object (ContactID, InvoiceID). Currencies, tax rates and
// reports have no ID field (they are keyed by Code, TaxType and report name), so
// their rows keep an empty Id.
//
//nolint:gochecknoglobals
var recordIDFields = map[string]string{
	"accounts":           "AccountID",
	"bankTransactions":   "BankTransactionID",
	"bankTransfers":      "BankTransferID",
	"batchPayments":      "BatchPaymentID",
	"brandingThemes":     "BrandingThemeID",
	"budgets":            "BudgetID",
	"contactGroups":      "ContactGroupID",
	"contacts":           "ContactID",
	"creditNotes":        "CreditNoteID",
	"invoices":           "InvoiceID",
	"items":              "ItemID",
	"journals":           "JournalID",
	"linkedTransactions": "LinkedTransactionID",
	"manualJournals":     "ManualJournalID",
	"organisation":       "OrganisationID",
	"overpayments":       "OverpaymentID",
	"paymentServices":    "PaymentServiceID",
	"payments":           "PaymentID",
	"prepayments":        "PrepaymentID",
	"purchaseOrders":     "PurchaseOrderID",
	"quotes":             "QuoteID",
	"repeatingInvoices":  "RepeatingInvoiceID",
	"trackingCategories": "TrackingCategoryID",
	"users":              "UserID",
}

func supportedOperations() components.EndpointRegistryInput {
	readSupport := []string{
		"accounts",
		"contacts",
		"bankTransactions",
		"bankTransfers",
		"batchPayments",
		"brandingThemes",
		"budgets",
		"contactGroups",
		"creditNotes",
		"currencies",
		"invoices",
		"items",
		"journals",
		"linkedTransactions",
		"manualJournals",
		"organisation",
		"overpayments",
		"paymentServices",
		"payments",
		"prepayments",
		"purchaseOrders",
		"quotes",
		"repeatingInvoices",
		"reports",
		"taxRates",
		"trackingCategories",
		"users",
	}

	writeSupport := []string{
		"bankTransactions",
		"bankTransfers",
		"contactGroups",
		"trackingCategories",
		"taxRates",
		"quotes",
		"purchaseOrders",
		"paymentServices",
		"manualJournals",
		"linkedTransactions",
		"items",
		"invoices",
		"currencies",
		"creditNotes",
		"contacts",
	}

	return components.EndpointRegistryInput{
		common.ModuleRoot: {
			{
				Endpoint: fmt.Sprintf("{%s}", strings.Join(readSupport, ",")),
				Support:  components.ReadSupport,
			},
			{
				Endpoint: fmt.Sprintf("{%s}", strings.Join(writeSupport, ",")),
				Support:  components.WriteSupport,
			},
		},
	}
}
