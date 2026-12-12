package providers

const (
	Netsuite Provider = "netsuite"

	// ModuleNetsuiteSuiteQL is a read-only module that uses SuiteQL to read data.
	ModuleNetsuiteSuiteQL = "suiteql"

	// ModuleNetsuiteRESTAPI is a read-write module that uses the REST API to read and write data.
	ModuleNetsuiteRESTAPI = "restapi"

	// ModuleNetsuiteRESTlet is a read-write module that uses a custom RESTlet script for CRUD and search.
	ModuleNetsuiteRESTlet = "restlet"
)

// nolint:lll,funlen
func init() {
	SetInfo(Netsuite, ProviderInfo{
		DisplayName: "NetSuite",
		AuthType:    Oauth2,
		BaseURL:     "https://{{.workspace}}.suitetalk.api.netsuite.com",
		Oauth2Opts: &Oauth2Opts{
			GrantType:                 AuthorizationCode,
			AuthURL:                   "https://{{.workspace}}.app.netsuite.com/app/login/oauth2/authorize.nl",
			TokenURL:                  "https://{{.workspace}}.suitetalk.api.netsuite.com/services/rest/auth/oauth2/v1/token",
			ExplicitScopesRequired:    true,
			ExplicitWorkspaceRequired: true,
			DocsURL:                   "https://docs.oracle.com/en/cloud/saas/netsuite/ns-online-help/section_157771733782.html#procedure_157838925981",
		},
		Support: Support{
			BulkWrite: BulkWriteSupport{
				Insert: false,
				Update: false,
				Upsert: false,
				Delete: false,
			},
			Proxy:     true,
			Read:      true,
			Subscribe: false,
			Delete:    true,
			Write:     true,
			Search: SearchSupport{
				Operators: SearchOperators{
					Equals: true,
				},
			},
		},
		DefaultModule: ModuleNetsuiteRESTAPI,
		Modules: &Modules{
			ModuleNetsuiteSuiteQL: {
				DisplayName: "NetSuite (SuiteQL)",
				BaseURL:     "https://{{.workspace}}.suitetalk.api.netsuite.com/services/rest/query",
				Support: Support{
					Proxy: true,
					Read:  true,
				},
			},
			ModuleNetsuiteRESTAPI: {
				DisplayName: "NetSuite (REST API)",
				BaseURL:     "https://{{.workspace}}.suitetalk.api.netsuite.com/services/rest/record",
				Support: Support{
					Proxy:  true,
					Read:   true,
					Delete: true,
					Write:  true,
				},
			},
			ModuleNetsuiteRESTlet: {
				DisplayName: "NetSuite (RESTlet)",
				BaseURL:     "https://{{.workspace}}.restlets.api.netsuite.com",
				Support: Support{
					Proxy:  true,
					Read:   true,
					Delete: true,
					Write:  true,
					Search: SearchSupport{
						Operators: SearchOperators{
							Equals: true,
						},
					},
				},
			},
		},
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1740403711/media/netsuite_1740403705.jpg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1740411027/netsuite_xtpygf.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1740403711/media/netsuite_1740403705.jpg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1740404009/media/netsuite_1740403997.svg",
			},
		},
		Metadata: &ProviderMetadata{
			Input: []MetadataItemInput{
				{
					Name:         "workspace",
					DisplayName:  "NetSuite URL Prefix",
					Prompt:       "If your NetSuite URL is `https://1234567-sb.app.netsuite.com`, then the prefix is `1234567-sb`.",
					DefaultValue: "1234567-sb",
					DocsURL:      "https://docs.oracle.com/en/cloud/saas/netsuite/ns-online-help/section_1498251763.html",
					ModuleDependencies: &ModuleDependencies{
						ModuleNetsuiteRESTAPI: ModuleDependency{},
						ModuleNetsuiteSuiteQL: ModuleDependency{},
						ModuleNetsuiteRESTlet: ModuleDependency{},
					},
				},
				{
					Name:        "scriptId",
					DisplayName: "RESTlet Script ID",
					DocsURL:     "https://docs.oracle.com/en/cloud/saas/netsuite/ns-online-help/section_4618456517.html",
					Prompt:      "This is an integer value for 'script' in your RESTlet's script deployment URL. If the URL is `/app/site/hosting/restlet.nl?script=3046&deploy=4`, then your script ID is `3046`.",
					ModuleDependencies: &ModuleDependencies{
						ModuleNetsuiteRESTlet: ModuleDependency{},
					},
				},
				{
					Name:        "deployId",
					DisplayName: "RESTlet Deploy ID",
					DocsURL:     "https://docs.oracle.com/en/cloud/saas/netsuite/ns-online-help/section_4618456517.html",
					Prompt:      "This is an integer value for 'deploy' in your RESTlet's script deployment URL. If the URL is `/app/site/hosting/restlet.nl?script=3046&deploy=4`, then your deploy ID is `4`.",
					ModuleDependencies: &ModuleDependencies{
						ModuleNetsuiteRESTlet: ModuleDependency{},
					},
				},
			},
			PostAuthentication: []MetadataItemPostAuthentication{
				{
					Name: "sessionTimezone",
					ModuleDependencies: &ModuleDependencies{
						ModuleNetsuiteRESTAPI: ModuleDependency{},
						ModuleNetsuiteSuiteQL: ModuleDependency{},
						ModuleNetsuiteRESTlet: ModuleDependency{},
					},
				},
				{
					Name: "sessionTimezoneIsDefault",
					ModuleDependencies: &ModuleDependencies{
						ModuleNetsuiteRESTAPI: ModuleDependency{},
						ModuleNetsuiteSuiteQL: ModuleDependency{},
						ModuleNetsuiteRESTlet: ModuleDependency{},
					},
				},
			},
		},
	})
}
