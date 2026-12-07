package journeysapp

import (
	"context"
	"net/http"

	"github.com/amp-labs/connectors/common/scanning/credscanning"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/customerapp"
	"github.com/amp-labs/connectors/test/utils"
)

var fieldRegion = credscanning.Field{
	Name:      "region",
	PathJSON:  "metadata.region",
	SuffixENV: "REGION",
}

func GetCustomerJourneysAppConnector(ctx context.Context) *customerapp.Connector {
	filePath := credscanning.LoadPath(providers.CustomerJourneysApp)
	reader := utils.MustCreateProvCredJSON(filePath, false, fieldRegion)

	metadata := map[string]string{}
	if region := reader.Get(fieldRegion); region != "" {
		metadata["region"] = region
	}

	conn, err := customerapp.NewConnector(
		customerapp.WithClient(ctx, http.DefaultClient,
			reader.Get(credscanning.Fields.ApiKey),
		),
		customerapp.WithMetadata(metadata),
	)
	if err != nil {
		utils.Fail("error creating Customer Journeys App connector", "error", err)
	}

	return conn
}
