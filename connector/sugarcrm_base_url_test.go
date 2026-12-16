package connector

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common/substitutions/catalogreplacer"
	"github.com/amp-labs/connectors/common/urlvalidator"
	"github.com/amp-labs/connectors/generic"
	"github.com/amp-labs/connectors/providers"
	"github.com/stretchr/testify/require"
)

// sugarCRMInfos are the ways to get from a connection's workspace to the URLs that requests are sent to.
// SugarCRM has no deep connector.
//
//nolint:gochecknoglobals
var sugarCRMInfos = map[string]func(workspace string) (*providers.ProviderInfo, error){
	"catalog": func(workspace string) (*providers.ProviderInfo, error) {
		return providers.ReadInfo(providers.SugarCRM, sugarCRMVariables(workspace)...)
	},
	"generic connector": func(workspace string) (*providers.ProviderInfo, error) {
		conn, err := generic.NewConnector(providers.SugarCRM,
			generic.WithAuthenticatedClient(http.DefaultClient),
			generic.WithWorkspace(workspace),
			generic.WithMetadata(map[string]string{"platform": "ampersand"}),
		)
		if err != nil {
			return nil, err
		}

		return conn.ProviderInfo, nil
	},
	"custom catalog": func(workspace string) (*providers.ProviderInfo, error) {
		catalog, err := providers.ReadCatalog()
		if err != nil {
			return nil, err
		}

		return providers.NewCustomCatalog(providers.WithCatalog(catalog)).
			ReadInfo(providers.SugarCRM, sugarCRMVariables(workspace)...)
	},
}

func sugarCRMVariables(workspace string) []catalogreplacer.CatalogVariable {
	return []catalogreplacer.CatalogVariable{
		catalogreplacer.CustomCatalogVariable{
			Plan: catalogreplacer.SubstitutionPlan{From: catalogreplacer.VariableWorkspace, To: workspace},
		},
		catalogreplacer.CustomCatalogVariable{
			Plan: catalogreplacer.SubstitutionPlan{From: "platform", To: "ampersand"},
		},
	}
}

func TestSugarCRMBaseURL(t *testing.T) {
	for name, resolve := range sugarCRMInfos {
		t.Run(name, func(t *testing.T) {
			setURLChecks(t, "false")

			for _, value := range []string{
				"https://mycompany.sugarondemand.com",
				// Companies can host Sugar themselves, on any host, port or path.
				"https://crm.example.com",
				"https://crm.example.com:8443",
				"https://www.example.com/crm",
			} {
				info, err := resolve(value)
				require.NoError(t, err, value)
				require.Equal(t, value+"/rest/v11_24", info.BaseURL)
				require.Equal(t, value+"/rest/v11_24/oauth2/token", info.Oauth2Opts.TokenURL)
			}

			for _, value := range []string{
				"mycompany.sugarondemand.com",
				"http://mycompany.sugarondemand.com",
				"http://localhost:8080",
				"https://localhost",
				"https://127.0.0.1",
				"https://10.0.0.1",
				"https://192.168.1.1:8443",
				"https://[::1]",
				"https://crm",
				"https://crm.internal",
				"https://crm.default.svc.cluster.local",
				"https://crm.example.com#",
				"https://crm.example.com/#x",
				"https://crm.example.com?",
				"https://crm.example.com/?x=",
				"https://user:pass@crm.example.com",
				"https://mycompany.sugarondemand.com@other.org",
			} {
				info, err := resolve(value)
				require.ErrorIs(t, err, urlvalidator.ErrInvalidURL, value)
				// Neither the base URL nor the token URL is available to send anything to.
				require.Nil(t, info, value)
			}
		})
	}
}

func TestSugarCRMBaseURLTrailingSlash(t *testing.T) {
	for name, resolve := range sugarCRMInfos {
		t.Run(name, func(t *testing.T) {
			setURLChecks(t, "false")

			for _, value := range []string{
				"https://mycompany.sugarondemand.com/",
				"https://www.example.com/crm/",
			} {
				_, err := resolve(value)
				require.ErrorIs(t, err, urlvalidator.ErrInvalidURL, value)
				require.ErrorContains(t, err, "invalid workspace for provider sugarCRM")
				require.ErrorContains(t, err, "must not end with a slash")
			}
		})
	}
}

func TestSugarCRMBaseURLRelaxed(t *testing.T) {
	for name, resolve := range sugarCRMInfos {
		t.Run(name, func(t *testing.T) {
			setURLChecks(t, "true")

			info, err := resolve("http://localhost:8080")
			require.NoError(t, err)
			require.Equal(t, "http://localhost:8080/rest/v11_24", info.BaseURL)
			require.Equal(t, "http://localhost:8080/rest/v11_24/oauth2/token", info.Oauth2Opts.TokenURL)
		})
	}
}
