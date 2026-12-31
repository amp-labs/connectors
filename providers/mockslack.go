package providers

// MockSlack is a subscribe-testing mock provider mimicking Slack. Its events parse through
// Slack's real SubscriptionEvent code (see GetObjectTypeSubscribeEventsList) while the connector
// answers without HTTP (see the mocksub package). Like Mock and MemStore, it is intentionally
// not registered in init() and must be set up manually by calling SetupMockSlackProvider().
const MockSlack Provider = "mockslack"

// SetupMockSlackProvider initializes the MockSlack provider configuration. Call this explicitly
// in tests that use the MockSlack provider. Like Slack, subscriptions are configured in the
// Slack app rather than created via API.
func SetupMockSlackProvider() {
	SetInfo(MockSlack, ProviderInfo{
		AuthType:    None,
		BaseURL:     "http://mockslack.test",
		DisplayName: "Mock Slack",
		Support: Support{
			Proxy:     true,
			Read:      true,
			Subscribe: true,
			Write:     true,
		},
		SubscribeRequirements: &SubscribeRequirements{
			SubscribeByAPI: new(false),
		},
	})
}
