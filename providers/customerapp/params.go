package customerapp

import (
	"context"
	"errors"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/paramsbuilder"
	"github.com/amp-labs/connectors/providers"
)

// DefaultPageSize is number of elements per page.
const DefaultPageSize = 50

// Option is a function which mutates the connector configuration.
type Option = func(params *parameters)

type parameters struct {
	paramsbuilder.Client

	// metadata holds optional connection inputs, such as "region".
	metadata map[string]string
}

func newParams(opts []Option) (*common.ConnectorParams, error) { // nolint:unused
	oldParams, err := paramsbuilder.Apply(parameters{}, opts)
	if err != nil {
		return nil, err
	}

	return &common.ConnectorParams{
		AuthenticatedClient: oldParams.Client.Caller.Client,
	}, nil
}

func (p parameters) ValidateParams() error {
	return errors.Join(
		p.Client.ValidateParams(),
	)
}

func WithClient(ctx context.Context, client *http.Client,
	apiKey string, opts ...common.HeaderAuthClientOption,
) Option {
	return func(params *parameters) {
		params.WithApiKeyHeaderClient(ctx, client, providers.CustomerJourneysApp, apiKey, opts...)
	}
}

// WithMetadata sets connection metadata. The optional "region" input is the API host
// prefix: "api" for the US data center (default) or "api-eu" for the EU one.
func WithMetadata(metadata map[string]string) Option {
	return func(params *parameters) {
		params.metadata = metadata
	}
}

func WithAuthenticatedClient(client common.AuthenticatedHTTPClient) Option {
	return func(params *parameters) {
		params.WithAuthenticatedClient(client)
	}
}
