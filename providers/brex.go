package providers

const Brex Provider = "brex"

func init() {
	// Brex API reference: https://developer.brex.com/
	SetInfo(Brex, ProviderInfo{
		DisplayName: "Brex",
		AuthType:    Oauth2,
		BaseURL:     "https://api.brex.com",
		Oauth2Opts: &Oauth2Opts{
			GrantType:                 AuthorizationCode,
			AuthURL:                   "https://accounts-api.brex.com/oauth2/default/v1/authorize",
			TokenURL:                  "https://accounts-api.brex.com/oauth2/default/v1/token",
			ExplicitScopesRequired:    true,
			ExplicitWorkspaceRequired: false,
		},
		Support: Support{
			BulkWrite: BulkWriteSupport{
				Insert: false,
				Update: false,
				Upsert: false,
				Delete: false,
			},
			Proxy:     false,
			Read:      false,
			Subscribe: false,
			Write:     false,
		},
	})
}
