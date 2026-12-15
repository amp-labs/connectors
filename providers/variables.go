package providers

import (
	"fmt"

	"github.com/amp-labs/connectors/common/substitutions"
)

// variableValidator checks the value of a catalog variable before it is substituted.
type variableValidator func(value string) error

// variableValidators holds the validators of each provider by variable name.
//
// They are kept in code rather than in ProviderInfo because the catalog can also be loaded from JSON,
// where a missing check would go unnoticed.
//
//nolint:gochecknoglobals
var variableValidators = make(map[Provider]map[string]variableValidator)

// setVariableValidator registers a check for a catalog variable whose value comes from the connection.
// It runs wherever the variable is substituted, so it covers the proxy and generic connectors as well as
// the provider's own connector. Like SetInfo it is not thread-safe and belongs in init.
func setVariableValidator(provider Provider, variable string, validate variableValidator) {
	if variableValidators[provider] == nil {
		variableValidators[provider] = make(map[string]variableValidator)
	}

	variableValidators[provider][variable] = validate
}

// validateVariables runs the provider's validators on the values about to be substituted. An empty value
// is skipped: it means that the connection has not supplied one, and it names no host.
func validateVariables(provider Provider, values substitutions.Registry[string]) error {
	for variable, validate := range variableValidators[provider] {
		value := values[variable]
		if value == "" {
			continue
		}

		if err := validate(value); err != nil {
			return fmt.Errorf("invalid %s for provider %s: %w", variable, provider, err)
		}
	}

	return nil
}
