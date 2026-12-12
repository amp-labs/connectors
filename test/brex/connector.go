package brex

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/scanning/credscanning"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/brex"
	"github.com/amp-labs/connectors/test/utils"
	"golang.org/x/oauth2"
)

func GetBrexConnector(ctx context.Context) *brex.Connector {
	filePath := credscanning.LoadPath(providers.Brex)
	reader := utils.MustCreateProvCredJSON(filePath, true)

	conn, err := brex.NewConnector(common.ConnectorParams{
		AuthenticatedClient: utils.NewOauth2Client(ctx, reader, getConfig),
	})
	if err != nil {
		utils.Fail("error creating brex connector", "error", err)
	}

	return conn
}

func getConfig(reader *credscanning.ProviderCredentials) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     reader.Get(credscanning.Fields.ClientId),
		ClientSecret: reader.Get(credscanning.Fields.ClientSecret),
		RedirectURL:  "http://localhost:8080/callbacks/v1/oauth",
		Endpoint: oauth2.Endpoint{
			AuthURL:   "https://accounts-api.brex.com/oauth2/default/v1/authorize",
			TokenURL:  "https://accounts-api.brex.com/oauth2/default/v1/token",
			AuthStyle: oauth2.AuthStyleAutoDetect,
		},
		Scopes: []string{
			"openid",
			"offline_access",
			"users",
			"departments",
			"locations",
			"titles",
			"cards",
			"cost_centers.readonly",
			"legal_entities.readonly",
			"expenses.card",
			"transactions.card.readonly",
			"accounts.card.readonly",
			"accounts.cash.readonly",
			"vendors",
			"transfers.readonly",
			"linked_accounts.readonly",
			"budgets",
			"fields.read",
		},
	}
}
