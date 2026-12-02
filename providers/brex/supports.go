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
		},
	}
}
