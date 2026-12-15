package connector

import (
	"net/http"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/substitutions/catalogreplacer"
	"github.com/amp-labs/connectors/common/urlvalidator"
	"github.com/amp-labs/connectors/generic"
	"github.com/amp-labs/connectors/providers"
	"github.com/stretchr/testify/require"
)

const gongBaseURLVariable = "api_base_url_for_customer"

// gongBaseURLs are the ways to get from a connection's base URL to a place that requests are sent.
//
//nolint:gochecknoglobals
var gongBaseURLs = map[string]func(baseURL string) (string, error){
	"deep connector": func(baseURL string) (string, error) {
		conn, err := New(providers.Gong, common.ConnectorParams{
			AuthenticatedClient: http.DefaultClient,
			Workspace:           baseURL,
		})
		if err != nil {
			return "", err
		}

		return conn.HTTPClient().Base, nil
	},
	// The proxy uses the generic connector, which never runs the Gong package's code.
	"generic connector": func(baseURL string) (string, error) {
		conn, err := generic.NewConnector(providers.Gong,
			generic.WithAuthenticatedClient(http.DefaultClient),
			generic.WithMetadata(map[string]string{gongBaseURLVariable: baseURL}),
		)
		if err != nil {
			return "", err
		}

		return conn.HTTPClient().Base, nil
	},
	"custom catalog": func(baseURL string) (string, error) {
		catalog, err := providers.ReadCatalog()
		if err != nil {
			return "", err
		}

		info, err := providers.NewCustomCatalog(providers.WithCatalog(catalog)).ReadInfo(providers.Gong,
			catalogreplacer.CustomCatalogVariable{
				Plan: catalogreplacer.SubstitutionPlan{From: gongBaseURLVariable, To: baseURL},
			})
		if err != nil {
			return "", err
		}

		return info.BaseURL, nil
	},
}

func setURLChecks(t *testing.T, allowed string) {
	t.Helper()

	t.Setenv(urlvalidator.EnvAllowHTTP, allowed)
	t.Setenv(urlvalidator.EnvAllowPrivateHosts, allowed)
	t.Setenv(urlvalidator.EnvAllowMissingProviderName, allowed)
	t.Setenv(urlvalidator.EnvDisallowedDomains, "")
	t.Setenv(urlvalidator.EnvMaxLength, "256")
}

func TestGongBaseURL(t *testing.T) {
	for name, resolve := range gongBaseURLs {
		t.Run(name, func(t *testing.T) {
			setURLChecks(t, "false")

			for _, value := range []string{
				"https://api.gong.io",
				"https://us-12345.api.gong.io",
				"https://company-17.api.gong.io",
				"https://api.eu.gong.io",
				"https://gong.customer.example.com",
				"https://gateway.example.com/Gong",
			} {
				got, err := resolve(value)
				require.NoError(t, err)
				require.Equal(t, value, got)
			}

			for _, value := range []string{
				"http://169.254.169.254",
				"http://metadata.google.internal",
				"http://metadata.google.internal/computeMetadata/v1/?x=",
				"https://169.254.169.254",
				"http://localhost:8080",
				"http://api.gong.io",
				"https://api.example.com",
				"https://api.gong.io@other.org",
			} {
				_, err := resolve(value)
				require.ErrorIs(t, err, urlvalidator.ErrInvalidURL, value)
			}
		})
	}
}

func TestGongBaseURLRelaxed(t *testing.T) {
	for name, resolve := range gongBaseURLs {
		t.Run(name, func(t *testing.T) {
			setURLChecks(t, "true")

			got, err := resolve("http://localhost:8080")
			require.NoError(t, err)
			require.Equal(t, "http://localhost:8080", got)
		})
	}
}

func TestGongBaseURLDefault(t *testing.T) {
	setURLChecks(t, "false")

	// A connection that has no base URL of its own keeps working.
	got, err := gongBaseURLs["deep connector"]("")
	require.NoError(t, err)
	require.Equal(t, "https://api.gong.io", got)
}
