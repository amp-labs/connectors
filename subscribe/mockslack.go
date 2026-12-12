package subscribe

import (
	"github.com/amp-labs/connectors/mocksub"
	"github.com/amp-labs/connectors/providers"
)

// mockSlackConfig is the subscribe-config bundle for the mockslack test provider. It mirrors
// slackConfig with verification bypassed, so no signing secret is needed. Slack webhooks are
// single JSON objects, so events are built by GetObjectTypeSubscribeEventsList rather than an
// event caster.
var mockSlackConfig = ProviderConfig{
	Verification: VerificationConfig{
		bypassed: true,
		verifierConnector: mocksub.NewConnector(providers.MockSlack,
			mocksub.WithRecordsOnlyInline(mocksub.SlackInlineObjects...)),
	},
}
