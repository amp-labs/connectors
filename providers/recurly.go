package providers

const Recurly Provider = "recurly"

func init() {
	SetInfo(Recurly, ProviderInfo{
		DisplayName: "Recurly",
		AuthType:    Basic,
		BaseURL:     "https://{{.region}}.recurly.com",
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
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722066457/media/recurly_1722066456.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722066434/media/recurly_1722066433.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1724365645/media/qjsvejkoowb3uzjrh7ev.png",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722066470/media/recurly_1722066469.svg",
			},
		},
		Metadata: &ProviderMetadata{
			Input: []MetadataItemInput{{
				Name:         "region",
				DisplayName:  "Region",
				DefaultValue: "v3",
				Prompt:       `API host prefix: "v3" for US (v3.recurly.com) or "v3.eu" for EU (v3.eu.recurly.com).`,
				DocsURL:      "https://recurly.com/developers/api/v2021-02-25/index.html",
			}},
		},
	})
}
