package ramp

import (
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/ramp/internal/metadata"
)

// sinceParamMap maps each object name to the query parameter used for incremental reads.
var sinceParamMap = map[string]string{ //nolint:gochecknoglobals
	"transactions":      "from_date",
	"reimbursements":    "updated_after",
	"vendors":           "from_updated_at",
	"vendors/credits":   "from_created_at",
	"funds":             "created_after",
	"bills":             "from_created_at",
	"bills/drafts":      "from_created_at",
	"receipts":          "created_after",
	"limits":            "created_after",
	"cashbacks":         "from_date",
	"transfers":         "from_date",
	"statements":        "from_date",
	"purchase-orders":   "from_created_at",
	"repayments":        "from_repaid_at",
	"memos":             "from_date",
	"audit-logs/events": "from_date",
	"trips":             "from_date",
	"unified-requests":  "from_created_at",
}

// writeObjects lists the objects that support create and/or update operations.
var writeObjects = []string{ //nolint:gochecknoglobals
	"departments",
	"locations",
	"vendors",
	"bills",
	"purchase-orders",
	"users",
	// Ramp replaced PATCH /cards/{id} with POST and PATCH on /cards/physical. Virtual cards stay
	// read-only: they can only be created through /cards/vault, which returns sensitive card details.
	"cards/physical",
	"spend-programs",
	"item-receipts",
	// receipts is read-only: POST /receipts takes a multipart/form-data file upload, while the
	// writer sends JSON.
}

// updateOnlyObjects lists write objects that Ramp lets you update but not create.
// Users can only be created through POST /users/deferred, an asynchronous invite that returns
// a task ID rather than a user, so the connector supports user updates only.
var updateOnlyObjects = datautils.NewSet("users") //nolint:gochecknoglobals

// recordsPath maps each object to the response field that holds its records.
// Most list endpoints wrap records in "data"; the ones listed here return a top-level array.
var recordsPath = datautils.NewDefaultMap(datautils.Map[string, string]{ //nolint:gochecknoglobals
	"unified-requests": "",
}, func(string) string {
	return "data"
})

// nestedArrayObjects lists objects whose "data" is declared in Ramp's spec as an array of arrays.
var nestedArrayObjects = datautils.NewSet("trips", "vendors/credits") //nolint:gochecknoglobals

func supportedOperations() components.EndpointRegistryInput {
	readSupport := metadata.Catalog.Objects.Keys()

	return components.EndpointRegistryInput{
		common.ModuleRoot: {
			{
				Endpoint: fmt.Sprintf("{%s}", strings.Join(readSupport, ",")),
				Support:  components.ReadSupport,
			},
			{
				Endpoint: fmt.Sprintf("{%s}", strings.Join(writeObjects, ",")),
				Support:  components.WriteSupport,
			},
		},
	}
}
