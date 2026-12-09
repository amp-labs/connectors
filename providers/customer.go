package providers

const (
	CustomerDataPipelines Provider = "customerDataPipelines"
	CustomerJourneysApp   Provider = "customerJourneysApp"
	CustomerJourneysTrack Provider = "customerJourneysTrack"
)

func init() { //nolint:funlen
	SetInfo(CustomerDataPipelines, ProviderInfo{
		DisplayName: "Customer.io Data Pipelines",
		AuthType:    Basic,
		BaseURL:     "https://{{.region}}.customer.io/v1",
		BasicOpts: &BasicAuthOpts{
			DocsURL: "https://customer.io/docs/api/cdp/#section/Authentication",
		},
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349458/media/customerDataPipelines_1722349458.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349482/media/customerDataPipelines_1722349482.svg",
			},
		},
		Support: Support{
			BulkWrite: BulkWriteSupport{
				Insert: false,
				Update: false,
				Upsert: false,
				Delete: false,
			},
			Proxy:     true,
			Read:      false,
			Subscribe: false,
			Write:     false,
		},
		Metadata: customerIORegionMetadata("cdp", "cdp-eu"),
	})

	SetInfo(CustomerJourneysApp, ProviderInfo{
		AuthType:    ApiKey,
		DisplayName: "Customer.io Journeys App",
		BaseURL:     "https://{{.region}}.customer.io",
		ApiKeyOpts: &ApiKeyOpts{
			AttachmentType: Header,
			Header: &ApiKeyOptsHeader{
				Name:        "Authorization",
				ValuePrefix: "Bearer ",
			},
			DocsURL: "https://customer.io/docs/api/app/#section/Authentication",
		},
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349458/media/customerDataPipelines_1722349458.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349482/media/customerDataPipelines_1722349482.svg",
			},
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
			Write:     true,
		},
		Metadata: customerIORegionMetadata("api", "api-eu"),
	})

	SetInfo(CustomerJourneysTrack, ProviderInfo{
		DisplayName: "Customer.io Journeys Track",
		AuthType:    Basic,
		BaseURL:     "https://{{.region}}.customer.io",
		BasicOpts: &BasicAuthOpts{
			DocsURL: "https://customer.io/docs/api/track/#section/Authentication",
		},
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349458/media/customerDataPipelines_1722349458.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349524/media/customerDataPipelines_1722349524.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722349482/media/customerDataPipelines_1722349482.svg",
			},
		},
		Support: Support{
			BulkWrite: BulkWriteSupport{
				Insert: false,
				Update: false,
				Upsert: false,
				Delete: false,
			},
			Proxy:     true,
			Read:      false,
			Subscribe: false,
			Write:     false,
		},
		Metadata: customerIORegionMetadata("track", "track-eu"),
	})
}

// Customer.io hosts each workspace in either the US or the EU data center.
// EU hosts append "-eu" to the API subdomain (api-eu, track-eu, cdp-eu).
// The region input holds that subdomain, and its default keeps existing
// connections on the US host.
// https://docs.customer.io/accounts-and-workspaces/data-centers/
func customerIORegionMetadata(usHost, euHost string) *ProviderMetadata {
	return &ProviderMetadata{
		Input: []MetadataItemInput{{
			Name:         "region",
			DisplayName:  "Region",
			DefaultValue: usHost,
			Prompt: `API host prefix: "` + usHost + `" for US (` + usHost + `.customer.io) or "` +
				euHost + `" for EU (` + euHost + `.customer.io).`,
			DocsURL: "https://docs.customer.io/accounts-and-workspaces/data-centers/",
		}},
	}
}
