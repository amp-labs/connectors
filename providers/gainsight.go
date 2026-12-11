package providers

const Gainsight Provider = "gainsight"

func init() {
	// Gainsight configuration
	SetInfo(Gainsight, ProviderInfo{
		DisplayName: "Gainsight",
		AuthType:    ApiKey,
		BaseURL:     "https://{{.workspace}}.gainsightcloud.com",
		ApiKeyOpts: &ApiKeyOpts{
			AttachmentType: Header,
			Header: &ApiKeyOptsHeader{
				Name: "accesskey",
			},
			DocsURL: "https://support.gainsight.com/gainsight_nxt/API_and_Developer_Docs/Generate_REST_API/Generate_REST_API_Access_Key", //nolint:lll
		},
		//nolint:all
		Media: &Media{
			DarkMode: &MediaTypeDarkMode{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722326070/media/const%20Gainsight%20Provider%20%3D%20%22gainsight%22_1722326070.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722326115/media/const%20Gainsight%20Provider%20%3D%20%22gainsight%22_1722326114.svg",
			},
			Regular: &MediaTypeRegular{
				IconURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722326012/media/const%20Gainsight%20Provider%20%3D%20%22gainsight%22_1722326012.svg",
				LogoURL: "https://res.cloudinary.com/dycvts6vp/image/upload/v1722326150/media/const%20Gainsight%20Provider%20%3D%20%22gainsight%22_1722326150.svg",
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
		Metadata: &ProviderMetadata{
			Input: []MetadataItemInput{
				{
					Name:        "workspace",
					DisplayName: "Workspace",
					Prompt: "Everything before `.gainsightcloud.com` in your Gainsight URL, including the region. " +
						"For example, if your URL is `https://mycompany.us2.gainsightcloud.com`, enter `mycompany.us2`.",
				},
			},
		},
	})
}
