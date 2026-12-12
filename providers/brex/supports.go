package brex

import (
	"fmt"
	"strings"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/internal/components"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/brex/metadata"
)

// sinceParamMap maps each object to the query parameter used for incremental reads.
// Card transactions filter on posted_at_date, the only time filter Brex offers for them.
var sinceParamMap = map[string]string{ //nolint:gochecknoglobals
	"expenses":                  "updated_at_start",
	"expenses/card":             "updated_at_start",
	"trips":                     "last_updated_after",
	"transactions/card/primary": "posted_at_start",
}

// writeObjects lists the objects that support create and update. Brex creates with POST on the
// list path and updates with PUT on the record path; omitted fields are left unchanged.
// Transfers are left read-only because creating one moves money.
var writeObjects = []string{ //nolint:gochecknoglobals
	"users",
	"departments",
	"locations",
	"titles",
	"cards",
	"vendors",
	"budgets",
	"spend_limits",
	"expenses/card",
}

// updateOnlyObjects can be updated but not created through their list path.
// Card expenses are created by card transactions, not through the API.
var updateOnlyObjects = datautils.NewSet("expenses/card") //nolint:gochecknoglobals

// recordIDFields names the response field holding the record ID when it isn't "id".
var recordIDFields = map[string]string{ //nolint:gochecknoglobals
	"budgets": "budget_id",
}

// unpaginatedObjects are listed in a single response and take no cursor or limit.
var unpaginatedObjects = datautils.NewSet("accounts/card", "accounts/cash") //nolint:gochecknoglobals

func supportedOperations() components.EndpointRegistryInput {
	readSupport := metadata.Schemas.ObjectNames().GetList(common.ModuleRoot)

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
