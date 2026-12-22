package servicenow

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/scanning/credscanning"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/servicenow"
	"github.com/amp-labs/connectors/test/utils"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// authEnv selects the auth flavour for live tests. "clientCredentials" uses the
// ServiceNowClientCredentials provider; anything else uses the default provider.
const authEnv = "SERVICENOW_AUTH"

func GetServiceNowConnector(ctx context.Context) *servicenow.Connector {
	if os.Getenv(authEnv) == "clientCredentials" {
		return GetServiceNowClientCredentialsConnector(ctx)
	}

	filePath := credscanning.LoadPath(providers.ServiceNow)
	reader := utils.MustCreateProvCredJSON(filePath, true)

	client, err := common.NewOAuthHTTPClient(ctx,
		common.WithOAuthClient(http.DefaultClient),
		common.WithOAuthConfig(getConfig(reader)),
		common.WithOAuthToken(reader.GetOauthToken()),
	)
	if err != nil {
		utils.Fail(err.Error())
	}

	conn, err := servicenow.NewConnector(common.ConnectorParams{
		AuthenticatedClient: client,
		Workspace:           reader.Get(credscanning.Fields.Workspace),
	})
	if err != nil {
		utils.Fail("create servicenow connector", "error: ", err)
	}

	return conn
}

func getConfig(reader *credscanning.ProviderCredentials) *oauth2.Config {
	workspace := reader.Get(credscanning.Fields.Workspace)

	cfg := &oauth2.Config{
		ClientID:     reader.Get(credscanning.Fields.ClientId),
		ClientSecret: reader.Get(credscanning.Fields.ClientSecret),
		RedirectURL:  "https://dev-api.withampersand.com/callbacks/v1/oauth",
		Endpoint: oauth2.Endpoint{
			AuthURL:   fmt.Sprintf("https://%s.service-now.com/oauth_auth.do", workspace),
			TokenURL:  fmt.Sprintf("https://%s.service-now.com/oauth_token.do", workspace),
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}

	return cfg
}

// GetServiceNowClientCredentialsConnector reads ./service-now-client-credentials-creds.json
// (clientId, clientSecret, metadata.workspace) and mints tokens with the client
// credentials grant.
func GetServiceNowClientCredentialsConnector(ctx context.Context) *servicenow.Connector {
	filePath := credscanning.LoadPath(providers.ServiceNowClientCredentials)
	reader := utils.MustCreateProvCredJSON(filePath, false)
	workspace := reader.Get(credscanning.Fields.Workspace)

	cfg := &clientcredentials.Config{
		ClientID:     reader.Get(credscanning.Fields.ClientId),
		ClientSecret: reader.Get(credscanning.Fields.ClientSecret),
		TokenURL:     fmt.Sprintf("https://%s.service-now.com/oauth_token.do", workspace),
		AuthStyle:    oauth2.AuthStyleInParams,
	}

	client, err := common.NewOAuthHTTPClient(ctx,
		common.WithOAuthClient(http.DefaultClient),
		common.WithTokenSource(cfg.TokenSource(ctx)),
	)
	if err != nil {
		utils.Fail(err.Error())
	}

	conn, err := servicenow.NewClientCredentialsConnector(common.ConnectorParams{
		AuthenticatedClient: client,
		Workspace:           workspace,
	})
	if err != nil {
		utils.Fail("create servicenow client credentials connector", "error: ", err)
	}

	return conn
}
