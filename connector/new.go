package connector

import (
	"errors"
	"strings"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/mocksub"
	"github.com/amp-labs/connectors/providers"
	"github.com/amp-labs/connectors/providers/acculynx"
	"github.com/amp-labs/connectors/providers/acuityscheduling"
	"github.com/amp-labs/connectors/providers/aha"
	"github.com/amp-labs/connectors/providers/aircall"
	"github.com/amp-labs/connectors/providers/amplitude"
	"github.com/amp-labs/connectors/providers/apollo"
	"github.com/amp-labs/connectors/providers/asana"
	"github.com/amp-labs/connectors/providers/ashby"
	"github.com/amp-labs/connectors/providers/atlassian"
	"github.com/amp-labs/connectors/providers/attio"
	"github.com/amp-labs/connectors/providers/auphan"
	"github.com/amp-labs/connectors/providers/avoma"
	"github.com/amp-labs/connectors/providers/aws"
	"github.com/amp-labs/connectors/providers/bamboohr"
	"github.com/amp-labs/connectors/providers/bentley"
	"github.com/amp-labs/connectors/providers/bigquery"
	"github.com/amp-labs/connectors/providers/bitbucket"
	"github.com/amp-labs/connectors/providers/blackbaud"
	"github.com/amp-labs/connectors/providers/blueshift"
	"github.com/amp-labs/connectors/providers/braintree"
	"github.com/amp-labs/connectors/providers/braze"
	"github.com/amp-labs/connectors/providers/breakcold"
	"github.com/amp-labs/connectors/providers/breezy"
	"github.com/amp-labs/connectors/providers/brevo"
	"github.com/amp-labs/connectors/providers/calendly"
	"github.com/amp-labs/connectors/providers/callrail"
	"github.com/amp-labs/connectors/providers/campaignmonitor"
	"github.com/amp-labs/connectors/providers/capsule"
	"github.com/amp-labs/connectors/providers/chargebee"
	"github.com/amp-labs/connectors/providers/chargeover"
	"github.com/amp-labs/connectors/providers/chilipiper"
	"github.com/amp-labs/connectors/providers/chorus"
	"github.com/amp-labs/connectors/providers/circleback"
	"github.com/amp-labs/connectors/providers/claricopilot"
	"github.com/amp-labs/connectors/providers/clarify"
	"github.com/amp-labs/connectors/providers/clickup"
	"github.com/amp-labs/connectors/providers/closecrm"
	"github.com/amp-labs/connectors/providers/cloudtalk"
	"github.com/amp-labs/connectors/providers/connectwise"
	"github.com/amp-labs/connectors/providers/constantcontact"
	"github.com/amp-labs/connectors/providers/copper"
	"github.com/amp-labs/connectors/providers/customerapp"
	"github.com/amp-labs/connectors/providers/databricks"
	"github.com/amp-labs/connectors/providers/devrev"
	"github.com/amp-labs/connectors/providers/dixa"
	"github.com/amp-labs/connectors/providers/docusign"
	"github.com/amp-labs/connectors/providers/drift"
	"github.com/amp-labs/connectors/providers/dropbox"
	"github.com/amp-labs/connectors/providers/dropboxsign"
	"github.com/amp-labs/connectors/providers/dynamicsbusiness"
	"github.com/amp-labs/connectors/providers/dynamicscrm"
	"github.com/amp-labs/connectors/providers/fastspring"
	"github.com/amp-labs/connectors/providers/fathom"
	"github.com/amp-labs/connectors/providers/fireflies"
	"github.com/amp-labs/connectors/providers/flatfile"
	"github.com/amp-labs/connectors/providers/fourfour"
	"github.com/amp-labs/connectors/providers/freshchat"
	"github.com/amp-labs/connectors/providers/freshdesk"
	"github.com/amp-labs/connectors/providers/front"
	"github.com/amp-labs/connectors/providers/g2"
	"github.com/amp-labs/connectors/providers/getresponse"
	"github.com/amp-labs/connectors/providers/github"
	"github.com/amp-labs/connectors/providers/gitlab"
	"github.com/amp-labs/connectors/providers/gong"
	"github.com/amp-labs/connectors/providers/google"
	"github.com/amp-labs/connectors/providers/gorgias"
	gotoconn "github.com/amp-labs/connectors/providers/goto"
	"github.com/amp-labs/connectors/providers/grain"
	"github.com/amp-labs/connectors/providers/granola"
	"github.com/amp-labs/connectors/providers/groove"
	"github.com/amp-labs/connectors/providers/gusto"
	"github.com/amp-labs/connectors/providers/happyfox"
	"github.com/amp-labs/connectors/providers/helpscoutmailbox"
	"github.com/amp-labs/connectors/providers/heyreach"
	"github.com/amp-labs/connectors/providers/highlevelstandard"
	"github.com/amp-labs/connectors/providers/highlevelwhitelabel"
	housecallpro "github.com/amp-labs/connectors/providers/housecallPro"
	"github.com/amp-labs/connectors/providers/hubspot"
	"github.com/amp-labs/connectors/providers/hunter"
	"github.com/amp-labs/connectors/providers/insightly"
	"github.com/amp-labs/connectors/providers/instantly"
	"github.com/amp-labs/connectors/providers/instantlyai"
	"github.com/amp-labs/connectors/providers/intercom"
	"github.com/amp-labs/connectors/providers/iterable"
	"github.com/amp-labs/connectors/providers/jobber"
	"github.com/amp-labs/connectors/providers/jump"
	"github.com/amp-labs/connectors/providers/justcall"
	"github.com/amp-labs/connectors/providers/kaseyavsax"
	"github.com/amp-labs/connectors/providers/keap"
	"github.com/amp-labs/connectors/providers/kit"
	"github.com/amp-labs/connectors/providers/klaviyo"
	"github.com/amp-labs/connectors/providers/lemlist"
	"github.com/amp-labs/connectors/providers/lever"
	"github.com/amp-labs/connectors/providers/lightfield"
	"github.com/amp-labs/connectors/providers/linear"
	"github.com/amp-labs/connectors/providers/linkedin"
	"github.com/amp-labs/connectors/providers/livestorm"
	"github.com/amp-labs/connectors/providers/lob"
	"github.com/amp-labs/connectors/providers/loxo"
	"github.com/amp-labs/connectors/providers/mailgun"
	"github.com/amp-labs/connectors/providers/marketo"
	"github.com/amp-labs/connectors/providers/meta"
	"github.com/amp-labs/connectors/providers/microsoft"
	"github.com/amp-labs/connectors/providers/mixmax"
	"github.com/amp-labs/connectors/providers/monday"
	"github.com/amp-labs/connectors/providers/netsuite"
	netsuitem2m "github.com/amp-labs/connectors/providers/netsuite/m2m"
	"github.com/amp-labs/connectors/providers/notion"
	"github.com/amp-labs/connectors/providers/nutshell"
	"github.com/amp-labs/connectors/providers/odoo"
	"github.com/amp-labs/connectors/providers/okta"
	"github.com/amp-labs/connectors/providers/orb"
	"github.com/amp-labs/connectors/providers/outplay"
	"github.com/amp-labs/connectors/providers/outreach"
	"github.com/amp-labs/connectors/providers/paddle"
	"github.com/amp-labs/connectors/providers/phoneburner"
	"github.com/amp-labs/connectors/providers/pinterest"
	"github.com/amp-labs/connectors/providers/pipedrive"
	"github.com/amp-labs/connectors/providers/pipeliner"
	"github.com/amp-labs/connectors/providers/podium"
	"github.com/amp-labs/connectors/providers/procore"
	"github.com/amp-labs/connectors/providers/pylon"
	"github.com/amp-labs/connectors/providers/quickbooks"
	"github.com/amp-labs/connectors/providers/ramp"
	"github.com/amp-labs/connectors/providers/recurly"
	"github.com/amp-labs/connectors/providers/reply"
	"github.com/amp-labs/connectors/providers/revenuecat"
	"github.com/amp-labs/connectors/providers/ringcentral"
	"github.com/amp-labs/connectors/providers/sageintacct"
	"github.com/amp-labs/connectors/providers/salesfinity"
	"github.com/amp-labs/connectors/providers/salesflare"
	"github.com/amp-labs/connectors/providers/salesforce"
	"github.com/amp-labs/connectors/providers/salesloft"
	"github.com/amp-labs/connectors/providers/seismic"
	"github.com/amp-labs/connectors/providers/sellsy"
	"github.com/amp-labs/connectors/providers/sendgrid"
	"github.com/amp-labs/connectors/providers/servicenow"
	"github.com/amp-labs/connectors/providers/shopify"
	"github.com/amp-labs/connectors/providers/slack"
	"github.com/amp-labs/connectors/providers/smartlead"
	"github.com/amp-labs/connectors/providers/snapchatads"
	"github.com/amp-labs/connectors/providers/snowflake"
	"github.com/amp-labs/connectors/providers/solarwinds"
	"github.com/amp-labs/connectors/providers/square"
	"github.com/amp-labs/connectors/providers/stripe"
	"github.com/amp-labs/connectors/providers/supersend"
	"github.com/amp-labs/connectors/providers/surveymonkey"
	"github.com/amp-labs/connectors/providers/talkdesk"
	"github.com/amp-labs/connectors/providers/teamleader"
	"github.com/amp-labs/connectors/providers/teamwork"
	"github.com/amp-labs/connectors/providers/webex"
	"github.com/amp-labs/connectors/providers/webflow"
	"github.com/amp-labs/connectors/providers/xero"
	"github.com/amp-labs/connectors/providers/zendeskchat"
	"github.com/amp-labs/connectors/providers/zendesksupport"
	"github.com/amp-labs/connectors/providers/zoho"
	"github.com/amp-labs/connectors/providers/zoom"
	"github.com/amp-labs/connectors/providers/zoominfo"
)

var ErrInvalidProvider = errors.New("invalid provider")

func New(provider providers.Provider, params common.ConnectorParams) (connectors.Connector, error) {
	constructor, ok := connectorConstructors[provider]
	if !ok {
		return nil, ErrInvalidProvider
	}

	return constructor(params)
}

var connectorConstructors = map[providers.Provider]outputConstructorFunc{ // nolint:gochecknoglobals
	providers.AWS:                               wrapper(newAWSConnector),
	providers.AccuLynx:                          wrapper(newAccuLynxConnector),
	providers.AcuityScheduling:                  wrapper(newAcuitySchedulingConnector),
	providers.Aha:                               wrapper(newAhaConnector),
	providers.Aircall:                           wrapper(newAircallConnector),
	providers.Amplitude:                         wrapper(newAmplitudeConnector),
	providers.Apollo:                            wrapper(newApolloConnector),
	providers.Asana:                             wrapper(newAsanaConnector),
	providers.Ashby:                             wrapper(newAshbyConnector),
	providers.Atlassian:                         wrapper(newAtlassianConnector),
	providers.Attio:                             wrapper(newAttioConnector),
	providers.Auphan:                            wrapper(newAuphanConnector),
	providers.AuphanSandbox:                     wrapper(newAuphanSandboxConnector),
	providers.Avoma:                             wrapper(newAvomaConnector),
	providers.Bentley:                           wrapper(newBentleyConnector),
	providers.BigQuery:                          wrapper(newBigQueryConnector),
	providers.Bitbucket:                         wrapper(newBitBucketConnector),
	providers.BambooHR:                          wrapper(newBambooHRConnector),
	providers.Blackbaud:                         wrapper(newBlackbaudConnector),
	providers.Blueshift:                         wrapper(newBlueshiftConnector),
	providers.Braintree:                         wrapper(newBraintreeConnector),
	providers.Braze:                             wrapper(newBrazeConnector),
	providers.Breezy:                            wrapper(newBreezyConnector),
	providers.Breakcold:                         wrapper(newBreakcoldConnector),
	providers.Brevo:                             wrapper(newBrevoConnector),
	providers.Calendly:                          wrapper(newCalendlyConnector),
	providers.CallRail:                          wrapper(newCallRail),
	providers.CampaignMonitor:                   wrapper(newCampaignMonitorConnector),
	providers.Capsule:                           wrapper(newCapsuleConnector),
	providers.ChargeOver:                        wrapper(newChargeOver),
	providers.Chargebee:                         wrapper(newChargebeeConnector),
	providers.ChiliPiper:                        wrapper(newChiliPiperConnector),
	providers.Chorus:                            wrapper(newChorusConnector),
	providers.Circleback:                        wrapper(newCirclebackConnector),
	providers.ClariCopilot:                      wrapper(newClariCopilotConnector),
	providers.Clarify:                           wrapper(newClarifyConnector),
	providers.ClickUp:                           wrapper(newClickUpConnector),
	providers.Close:                             wrapper(newCloseConnector),
	providers.CloudTalk:                         wrapper(newCloudTalkConnector),
	providers.ConnectWise:                       wrapper(newConnectWiseConnector),
	providers.ConstantContact:                   wrapper(newConstantContactConnector),
	providers.Copper:                            wrapper(newCopperConnector),
	providers.CustomerJourneysApp:               wrapper(newCustomerJourneysAppConnector),
	providers.Databricks:                        wrapper(newDatabricksConnector),
	providers.DevRev:                            wrapper(newDevRevConnector),
	providers.Dixa:                              wrapper(newDixaConnector),
	providers.Docusign:                          wrapper(newDocusignConnector),
	providers.Drift:                             wrapper(newDriftConnector),
	providers.Dropbox:                           wrapper(newDropboxConnector),
	providers.DropboxSign:                       wrapper(newDropboxSignConnector),
	providers.DynamicsBusinessCentral:           wrapper(newDynamicsBusinessCentral),
	providers.DynamicsCRM:                       wrapper(newDynamicsCRMConnector),
	providers.FastSpring:                        wrapper(newFastSpringConnector),
	providers.Fathom:                            wrapper(newFathomConnector),
	providers.Fireflies:                         wrapper(newFirefliesConnector),
	providers.Flatfile:                          wrapper(newFlatfileConnector),
	providers.FourFour:                          wrapper(newFourFourConnector),
	providers.Freshchat:                         wrapper(newFreshchatConnector),
	providers.Freshdesk:                         wrapper(newFreshdeskConnector),
	providers.Front:                             wrapper(newFrontConnector),
	providers.G2:                                wrapper(newG2Connector),
	providers.GetResponse:                       wrapper(newGetResponseConnector),
	providers.GitLab:                            wrapper(newGitLabConnector),
	providers.Github:                            wrapper(newGithubConnector),
	providers.Gong:                              wrapper(newGongConnector),
	providers.Google:                            wrapper(newGoogleConnector),
	providers.GoogleWorkspaceDelegation:         wrapper(newGoogleWorkspaceDelegationConnector),
	providers.Gorgias:                           wrapper(newGorgiasConnector),
	providers.GoTo:                              wrapper(newGoToConnector),
	providers.Grain:                             wrapper(newGrainConnector),
	providers.Granola:                           wrapper(newGranolaConnector),
	providers.Groove:                            wrapper(newGrooveConnector),
	providers.Gusto:                             wrapper(newGustoConnector),
	providers.GustoDemo:                         wrapper(newGustoDemoConnector),
	providers.HappyFox:                          wrapper(newHappyFoxConnector),
	providers.HelpScoutMailbox:                  wrapper(newHelpScoutMailboxConnector),
	providers.HeyReach:                          wrapper(newHeyReachConnector),
	providers.HighLevelStandard:                 wrapper(newHighLevelStandardConnector),
	providers.HighLevelWhiteLabel:               wrapper(newHighLevelWhiteLabelConnector),
	providers.HousecallPro:                      wrapper(newHousecallProConnector),
	providers.Hubspot:                           wrapper(newHubspotConnector),
	providers.Hunter:                            wrapper(newHunterConnector),
	providers.Insightly:                         wrapper(newInsightlyConnector),
	providers.Instantly:                         wrapper(newInstantlyConnector),
	providers.InstantlyAI:                       wrapper(newInstantlyAIConnector),
	providers.Intercom:                          wrapper(newIntercomConnector),
	providers.Iterable:                          wrapper(newIterableConnector),
	providers.Jobber:                            wrapper(newJobberConnector),
	providers.Jump:                              wrapper(newJumpConnector),
	providers.JustCall:                          wrapper(newJustCallConnector),
	providers.KaseyaVSAX:                        wrapper(newKaseyaVSAXConnector),
	providers.Keap:                              wrapper(newKeapConnector),
	providers.Kit:                               wrapper(newKitConnector),
	providers.Klaviyo:                           wrapper(newKlaviyoConnector),
	providers.Lemlist:                           wrapper(newLemlistConnector),
	providers.Lever:                             wrapper(newLeverConnector),
	providers.Lightfield:                        wrapper(newLightfieldConnector),
	providers.Linear:                            wrapper(newLinearConnector),
	providers.LinkedIn:                          wrapper(newLinkedInConnector),
	providers.Livestorm:                         wrapper(newLivestormConnector),
	providers.Lob:                               wrapper(newLobConnector),
	providers.Loxo:                              wrapper(newLoxoConnector),
	providers.Mailgun:                           wrapper(newMailgunConnector),
	providers.Marketo:                           wrapper(newMarketoConnector),
	providers.Meta:                              wrapper(newMetaConnector),
	providers.Microsoft:                         wrapper(newMicrosoftConnector),
	providers.MicrosoftAdminConsent:             wrapper(newMicrosoftAdminConsentConnector),
	providers.Mixmax:                            wrapper(newMixmaxConnector),
	providers.MockAttio:                         wrapper(newMockAttioConnector),
	providers.MockConnectWise:                   wrapper(newMockConnectWiseConnector),
	providers.MockGmail:                         wrapper(newMockGmailConnector),
	providers.MockHubspot:                       wrapper(newMockHubspotConnector),
	providers.MockSalesforce:                    wrapper(newMockSalesforceConnector),
	providers.MockSalesloft:                     wrapper(newMockSalesloftConnector),
	providers.MockSlack:                         wrapper(newMockSlackConnector),
	providers.Monday:                            wrapper(newMondayConnector),
	providers.Netsuite:                          wrapper(newNetsuiteConnector),
	providers.NetsuiteM2M:                       wrapper(newNetsuiteM2MConnector),
	providers.Notion:                            wrapper(newNotionConnector),
	providers.Nutshell:                          wrapper(newNutshellConnector),
	providers.Odoo:                              wrapper(newOdooConnector),
	providers.Okta:                              wrapper(newOktaConnector),
	providers.Orb:                               wrapper(newOrbConnector),
	providers.Outplay:                           wrapper(newOutplayConnector),
	providers.Outreach:                          wrapper(newOutreachConnector),
	providers.Paddle:                            wrapper(newPaddleConnector),
	providers.PhoneBurner:                       wrapper(newPhoneBurnerConnector),
	providers.Pinterest:                         wrapper(newPinterestConnector),
	providers.Pipedrive:                         wrapper(newPipedriveConnector),
	providers.Pipeliner:                         wrapper(newPipelinerConnector),
	providers.Podium:                            wrapper(newPodiumConnector),
	providers.Procore:                           wrapper(newProcoreConnector),
	providers.ProcoreSandbox:                    wrapper(newProcoreSandboxConnector),
	providers.Pylon:                             wrapper(newPylonConnector),
	providers.QuickBooks:                        wrapper(newQuickbooksConnector),
	providers.QuickbooksSandbox:                 wrapper(newQuickbooksSandboxConnector),
	providers.Ramp:                              wrapper(newRampConnector),
	providers.RampDemo:                          wrapper(newRampDemoConnector),
	providers.Recurly:                           wrapper(newRecurlyConnector),
	providers.Reply:                             wrapper(newReplyConnector),
	providers.RevenueCat:                        wrapper(newRevenueCatConnector),
	providers.RingCentral:                       wrapper(newRingCentral),
	providers.SageIntacct:                       wrapper(newSageIntacctConnector),
	providers.SageIntacctClientCredentials:      wrapper(newSageIntacctClientCredentialsConnector),
	providers.Salesfinity:                       wrapper(newSalesfinityConnector),
	providers.Salesflare:                        wrapper(newSalesflareConnector),
	providers.Salesforce:                        wrapper(newSalesforceConnector),
	providers.SalesforceCustomClientCredentials: wrapper(newSalesforceCustomClientCredentialsConnector),
	providers.SalesforceJWT:                     wrapper(newSalesforceJWTConnector),
	providers.Salesloft:                         wrapper(newSalesloftConnector),
	providers.Seismic:                           wrapper(newSeismicConnector),
	providers.Sellsy:                            wrapper(newSellsyConnector),
	providers.SendGrid:                          wrapper(newSendGridConnector),
	providers.ServiceNow:                        wrapper(newServiceNowConnector),
	providers.ServiceNowPKCE:                    wrapper(newServiceNowPKCEConnector),
	providers.ServiceNowClientCredentials:       wrapper(newServiceNowClientCredentialsConnector),
	providers.Shopify:                           wrapper(newShopifyConnector),
	providers.Slack:                             wrapper(newSlackBotConnector),
	providers.SlackUserScope:                    wrapper(newSlackUserConnector),
	providers.Smartlead:                         wrapper(newSmartleadConnector),
	providers.SnapchatAds:                       wrapper(newSnapchatAdsConnector),
	providers.Snowflake:                         wrapper(newSnowflakeConnector),
	providers.SolarWindsServiceDesk:             wrapper(newSolarWindsConnector),
	providers.Stripe:                            wrapper(newStripeConnector),
	providers.Square:                            wrapper(newSquareConnector),
	providers.SquareSandbox:                     wrapper(newSquareSandboxConnector),
	providers.SuperSend:                         wrapper(newSuperSendConnector),
	providers.SurveyMonkey:                      wrapper(newSurveyMonkeyConnector),
	providers.Talkdesk:                          wrapper(newTalkdeskConnector),
	providers.Teamleader:                        wrapper(newTeamleaderConnector),
	providers.Teamwork:                          wrapper(newTeamworkConnector),
	providers.Webex:                             wrapper(newWebexConnector),
	providers.Webflow:                           wrapper(newWebflowConnector),
	providers.Xero:                              wrapper(newXeroConnector),
	providers.ZendeskChat:                       wrapper(newZendeskChatConnector),
	providers.ZendeskSupport:                    wrapper(newZendeskSupportConnector),
	providers.Zoho:                              wrapper(newZohoConnector),
	providers.Zoom:                              wrapper(newZoomConnector),
	providers.ZoomInfo:                          wrapper(newZoomInfoConnector),
}

type outputConstructorFunc func(p common.ConnectorParams) (connectors.Connector, error)

type inputConstructorFunc[T connectors.Connector] func(p common.ConnectorParams) (T, error)

func wrapper[T connectors.Connector](input inputConstructorFunc[T]) outputConstructorFunc {
	return func(p common.ConnectorParams) (connectors.Connector, error) {
		return input(p)
	}
}

func newSalesflareConnector(params common.ConnectorParams) (*salesflare.Connector, error) {
	return salesflare.NewConnector(params)
}

func newSalesforceConnector(params common.ConnectorParams) (*salesforce.Connector, error) {
	opts := []salesforce.Option{
		salesforce.WithAuthenticatedClient(params.AuthenticatedClient),
		salesforce.WithWorkspace(params.Workspace),
		salesforce.WithModule(params.Module),
		salesforce.WithMetadata(params.Metadata),
	}

	if field, ok := params.Metadata["timestampColumn"]; ok && field != "" {
		opts = append(opts, salesforce.WithTimestampColumn(field, extractAlternateTimestampUsingObjects(params.Metadata)))
	}

	return salesforce.NewConnector(opts...)
}

// newSalesforceCustomClientCredentialsConnector builds a Salesforce connector
// under the SalesforceCustomClientCredentials twin provider. It reuses the
// standard salesforce.Connector implementation — the only difference is the
// provider name, which determines which ProviderInfo is loaded and therefore
// which hosts the connector addresses.
func newSalesforceCustomClientCredentialsConnector(params common.ConnectorParams) (*salesforce.Connector, error) {
	opts := []salesforce.Option{
		salesforce.WithProvider(providers.SalesforceCustomClientCredentials),
		salesforce.WithAuthenticatedClient(params.AuthenticatedClient),
		salesforce.WithWorkspace(params.Workspace),
		salesforce.WithModule(params.Module),
		salesforce.WithMetadata(params.Metadata),
	}

	if field, ok := params.Metadata["timestampColumn"]; ok && field != "" {
		opts = append(opts, salesforce.WithTimestampColumn(field, extractAlternateTimestampUsingObjects(params.Metadata)))
	}

	return salesforce.NewConnector(opts...)
}

// newSalesforceJWTConnector builds a Salesforce connector under the
// SalesforceJWT twin provider. It reuses the standard salesforce.Connector
// implementation — the only differences are the provider name (which
// determines which ProviderInfo is loaded) and the pre-authenticated HTTP
// client, which has already been wired with the JWT Bearer token source by
// the server-side dispatcher.
func newSalesforceJWTConnector(params common.ConnectorParams) (*salesforce.Connector, error) {
	opts := []salesforce.Option{
		salesforce.WithProvider(providers.SalesforceJWT),
		salesforce.WithAuthenticatedClient(params.AuthenticatedClient),
		salesforce.WithWorkspace(params.Workspace),
		salesforce.WithModule(params.Module),
		salesforce.WithMetadata(params.Metadata),
	}

	if field, ok := params.Metadata["timestampColumn"]; ok && field != "" {
		opts = append(opts, salesforce.WithTimestampColumn(field, extractAlternateTimestampUsingObjects(params.Metadata)))
	}

	return salesforce.NewConnector(opts...)
}

// alternateTimestampMetadataSuffix is the suffix on per-object metadata keys
// that opt that object into the alternate timestamp column. For example, a
// metadata entry "Account_timestampColumnCreateTime" opts Account into
// salesforce.WithTimestampColumn's overridden column for incremental reads.
// Object names are matched case-insensitively because getTimestampColumn
// lowercases the lookup.
const alternateTimestampMetadataSuffix = "_timestampColumnCreateTime"

// extractAlternateTimestampUsingObjects walks the connector metadata for
// "<ObjectName>_timestampColumnCreateTime" entries and returns the set of
// objects (keyed lowercase, matching the runtime lookup) that opt into the
// alternate timestamp column. Returns an empty map (never nil) so callers can
// rely on lookups without nil-checking.
func extractAlternateTimestampUsingObjects(metadata map[string]string) map[common.ObjectName]bool {
	objects := make(map[common.ObjectName]bool)

	for key := range metadata {
		if !strings.HasSuffix(key, alternateTimestampMetadataSuffix) {
			continue
		}

		object := strings.TrimSuffix(key, alternateTimestampMetadataSuffix)
		if object == "" {
			continue
		}

		objects[common.ObjectName(strings.ToLower(object))] = true
	}

	return objects
}

func newHubspotConnector(params common.ConnectorParams) (*hubspot.Connector, error) {
	return hubspot.NewConnector(params)
}

func newDocusignConnector(
	params common.ConnectorParams,
) (*docusign.Connector, error) {
	return docusign.NewConnector(
		docusign.WithAuthenticatedClient(params.AuthenticatedClient),
		docusign.WithMetadata(params.Metadata),
	)
}

func newIntercomConnector(
	params common.ConnectorParams,
) (*intercom.Connector, error) {
	return intercom.NewConnector(
		intercom.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newSalesloftConnector(
	params common.ConnectorParams,
) (*salesloft.Connector, error) {
	return salesloft.NewConnector(
		salesloft.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

// newMockSalesloftConnector constructs the mocksalesloft subscribe-testing connector (see the
// mocksub package). ConnectorParams is ignored: the mock talks to no HTTP API and serves canned
// records from the provider's process-wide mocksub store.
func newMockSalesloftConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockSalesloft, mocksub.WithMissingIdsReported()), nil
}

// newMockHubspotConnector constructs the mockhubspot subscribe-testing connector (see the
// mocksub package). ConnectorParams is ignored: the mock talks to no HTTP API and serves canned
// records from the provider's process-wide mocksub store.
func newMockHubspotConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockHubspot, mocksub.WithMissingIdsReported()), nil
}

// newMockAttioConnector constructs the mockattio subscribe-testing connector (see the mocksub
// package). ConnectorParams is ignored: the mock talks to no HTTP API and serves canned records
// from the provider's process-wide mocksub store. The object-name resolver stands in for
// Attio's API-backed GetObjectNameFromEvent, answering record.* events' id.object_id from the
// same store's seeded object-name index.
func newMockAttioConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	store := mocksub.StoreFor(providers.MockAttio)

	return mocksub.NewConnector(
		providers.MockAttio,
		mocksub.WithObjectNameFromEvent(mocksub.ObjectIDIndexResolver(store)),
		mocksub.WithMissingIdsReported(),
	), nil
}

// newMockSalesforceConnector constructs the mocksalesforce subscribe-testing connector (see the
// mocksub package). ConnectorParams is ignored: the mock talks to no HTTP API and serves canned
// records from the provider's process-wide mocksub store.
func newMockSalesforceConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockSalesforce, mocksub.WithMissingIdsReported()), nil
}

// newMockConnectWiseConnector constructs the mockconnectwise subscribe-testing connector (see
// the mocksub package). ConnectorParams is ignored: the mock talks to no HTTP API and serves
// canned records from the provider's process-wide mocksub store. It does not report missing ids
// as failures, because the real ConnectWise connector does not.
func newMockConnectWiseConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockConnectWise), nil
}

// newMockGmailConnector constructs the mockgmail subscribe-testing connector (see the mocksub
// package). ConnectorParams is ignored: the mock talks to no HTTP API and serves canned records
// from the provider's process-wide mocksub store.
func newMockGmailConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockGmail, mocksub.WithMissingIdsReported()), nil
}

// newMockSlackConnector constructs the mockslack subscribe-testing connector (see the mocksub
// package). ConnectorParams is ignored: the mock talks to no HTTP API. Like Slack, it answers
// GetRecordsByIds for messages with common.ErrRecordsOnlyInline.
func newMockSlackConnector(_ common.ConnectorParams) (*mocksub.Connector, error) {
	return mocksub.NewConnector(providers.MockSlack, mocksub.WithRecordsOnlyInline(mocksub.SlackInlineObjects...)), nil
}

func newDynamicsCRMConnector(
	params common.ConnectorParams,
) (*dynamicscrm.Connector, error) {
	return dynamicscrm.NewConnector(
		dynamicscrm.WithWorkspace(params.Workspace),
		dynamicscrm.WithAuthenticatedClient(params.AuthenticatedClient),
		dynamicscrm.WithMetadata(params.Metadata),
	)
}

func newOutreachConnector(
	params common.ConnectorParams,
) (*outreach.Connector, error) {
	return outreach.NewConnector(
		outreach.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newZendeskSupportConnector(
	params common.ConnectorParams,
) (*zendesksupport.Connector, error) {
	return zendesksupport.NewConnector(
		zendesksupport.WithWorkspace(params.Workspace),
		zendesksupport.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newAtlassianConnector(
	params common.ConnectorParams,
) (*atlassian.Connector, error) {
	return atlassian.NewConnector(params)
}

func newPipelinerConnector(
	params common.ConnectorParams,
) (*pipeliner.Connector, error) {
	return pipeliner.NewConnector(params)
}

func newSmartleadConnector(
	params common.ConnectorParams,
) (*smartlead.Connector, error) {
	return smartlead.NewConnector(
		smartlead.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newMarketoConnector(
	params common.ConnectorParams,
) (*marketo.Connector, error) {
	return marketo.NewConnector(
		marketo.WithWorkspace(params.Workspace),
		marketo.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newMetaConnector(
	params common.ConnectorParams,
) (*meta.Connector, error) {
	return meta.NewConnector(params)
}

func newMicrosoftConnector(
	params common.ConnectorParams,
) (*microsoft.Connector, error) {
	return microsoft.NewConnector(params)
}

func newMicrosoftAdminConsentConnector(
	params common.ConnectorParams,
) (*microsoft.Connector, error) {
	return microsoft.NewConnectorForProvider(providers.MicrosoftAdminConsent, params)
}

func newInstantlyConnector(
	params common.ConnectorParams,
) (*instantly.Connector, error) {
	return instantly.NewConnector(
		instantly.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newApolloConnector(
	params common.ConnectorParams,
) (*apollo.Connector, error) {
	return apollo.NewConnector(
		apollo.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newGongConnector(
	params common.ConnectorParams,
) (*gong.Connector, error) {
	var args []gong.Option

	if len(params.Workspace) > 0 {
		args = append(args, gong.WithWorkspace(params.Workspace))
	}

	return gong.NewConnector(append(args, gong.WithAuthenticatedClient(params.AuthenticatedClient))...)
}

func newAttioConnector(
	params common.ConnectorParams,
) (*attio.Connector, error) {
	return attio.NewConnector(
		attio.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newPipedriveConnector(
	params common.ConnectorParams,
) (*pipedrive.Connector, error) {
	return pipedrive.NewConnector(
		pipedrive.WithAuthenticatedClient(params.AuthenticatedClient),
		pipedrive.WithModule(params.Module),
	)
}

//nolint:cyclop
func newZohoConnector(
	params common.ConnectorParams,
) (*zoho.Connector, error) {
	domains, err := zoho.GetDomainsForLocation("us")
	if err != nil {
		return nil, err
	}

	if params.Metadata != nil {
		apiDomain, found := params.Metadata["zoho_api_domain"]
		if found && apiDomain != "" {
			domains.ApiDomain = apiDomain
		}

		deskDomain, found := params.Metadata["zoho_desk_domain"]
		if found && deskDomain != "" {
			domains.DeskDomain = deskDomain
		}

		tokenDomain, found := params.Metadata["zoho_token_domain"]
		if found && tokenDomain != "" {
			domains.TokenDomain = tokenDomain
		}

		mailDomain, found := params.Metadata["zoho_mail_domain"]
		if found && mailDomain != "" {
			domains.MailDomain = mailDomain
		}
	}

	return zoho.NewConnector(
		zoho.WithAuthenticatedClient(params.AuthenticatedClient),
		zoho.WithModule(params.Module),
		zoho.WithDomains(domains),
		// Metadata carries connection values resolved by the platform, e.g. the
		// zohoMailAccountId catalog variable saved by post-authentication.
		zoho.WithMetadata(params.Metadata),
	)
}

func newClariCopilotConnector(
	params common.ConnectorParams,
) (*claricopilot.Connector, error) {
	return claricopilot.NewConnector(params)
}

func newCloseConnector(
	params common.ConnectorParams,
) (*closecrm.Connector, error) {
	return closecrm.NewConnector(
		closecrm.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newCloudTalkConnector(
	params common.ConnectorParams,
) (*cloudtalk.Connector, error) {
	return cloudtalk.NewConnector(params)
}

func newConnectWiseConnector(
	params common.ConnectorParams,
) (*connectwise.Connector, error) {
	return connectwise.NewConnector(params)
}

func newKlaviyoConnector(
	params common.ConnectorParams,
) (*klaviyo.Connector, error) {
	return klaviyo.NewConnector(
		klaviyo.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newCustomerJourneysAppConnector(
	params common.ConnectorParams,
) (*customerapp.Connector, error) {
	return customerapp.NewConnector(
		customerapp.WithAuthenticatedClient(params.AuthenticatedClient),
		customerapp.WithMetadata(params.Metadata),
	)
}

func newConstantContactConnector(
	params common.ConnectorParams,
) (*constantcontact.Connector, error) {
	return constantcontact.NewConnector(
		constantcontact.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newCopperConnector(
	params common.ConnectorParams,
) (*copper.Connector, error) {
	return copper.NewConnector(params)
}

func newKeapConnector(
	params common.ConnectorParams,
) (*keap.Connector, error) {
	return keap.NewConnector(
		keap.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newKitConnector(
	params common.ConnectorParams,
) (*kit.Connector, error) {
	return kit.NewConnector(
		kit.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newIterableConnector(
	params common.ConnectorParams,
) (*iterable.Connector, error) {
	return iterable.NewConnector(
		iterable.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newAsanaConnector(
	params common.ConnectorParams,
) (*asana.Connector, error) {
	return asana.NewConnector(
		asana.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newStripeConnector(
	params common.ConnectorParams,
) (*stripe.Connector, error) {
	return stripe.NewConnector(params)
}

func newZoomConnector(
	params common.ConnectorParams,
) (*zoom.Connector, error) {
	return zoom.NewConnector(params)
}

func newBrevoConnector(
	params common.ConnectorParams,
) (*brevo.Connector, error) {
	return brevo.NewConnector(params)
}

func newBlueshiftConnector(
	params common.ConnectorParams,
) (*blueshift.Connector, error) {
	return blueshift.NewConnector(params)
}

func newAshbyConnector(
	params common.ConnectorParams,
) (*ashby.Connector, error) {
	return ashby.NewConnector(params)
}

func newGithubConnector(
	params common.ConnectorParams,
) (*github.Connector, error) {
	return github.NewConnector(params)
}

func newAhaConnector(
	params common.ConnectorParams,
) (*aha.Connector, error) {
	return aha.NewConnector(params)
}

func newClickUpConnector(
	params common.ConnectorParams,
) (*clickup.Connector, error) {
	return clickup.NewConnector(params)
}

func newMondayConnector(
	params common.ConnectorParams,
) (*monday.Connector, error) {
	return monday.NewConnector(params)
}

func newNotionConnector(
	params common.ConnectorParams,
) (*notion.Connector, error) {
	return notion.NewConnector(params)
}

func newNutshellConnector(
	params common.ConnectorParams,
) (*nutshell.Connector, error) {
	return nutshell.NewConnector(params)
}

func newOktaConnector(
	params common.ConnectorParams,
) (*okta.Connector, error) {
	return okta.NewConnector(params)
}

func newOdooConnector(
	params common.ConnectorParams,
) (*odoo.Connector, error) {
	return odoo.NewConnector(params)
}

func newHeyReachConnector(
	params common.ConnectorParams,
) (*heyreach.Connector, error) {
	return heyreach.NewConnector(params)
}

func newAWSConnector(
	params common.ConnectorParams,
) (*aws.Connector, error) {
	return aws.NewConnector(params)
}

func newDriftConnector(
	params common.ConnectorParams,
) (*drift.Connector, error) {
	return drift.NewConnector(params)
}

func newDynamicsBusinessCentral(
	params common.ConnectorParams,
) (*dynamicsbusiness.Connector, error) {
	return dynamicsbusiness.NewConnector(params)
}

func newMixmaxConnector(
	params common.ConnectorParams,
) (*mixmax.Connector, error) {
	return mixmax.NewConnector(params)
}

func newDixaConnector(
	params common.ConnectorParams,
) (*dixa.Connector, error) {
	return dixa.NewConnector(params)
}

func newDatabricksConnector(
	params common.ConnectorParams,
) (*databricks.Connector, error) {
	return databricks.NewConnector(params)
}

func newFlatfileConnector(
	params common.ConnectorParams,
) (*flatfile.Connector, error) {
	return flatfile.NewConnector(params)
}

func newFrontConnector(
	params common.ConnectorParams,
) (*front.Connector, error) {
	return front.NewConnector(params)
}

func newGetResponseConnector(
	params common.ConnectorParams,
) (*getresponse.Connector, error) {
	return getresponse.NewConnector(params)
}

func newFreshchatConnector(
	params common.ConnectorParams,
) (*freshchat.Connector, error) {
	return freshchat.NewConnector(params)
}

func newFreshdeskConnector(
	params common.ConnectorParams,
) (*freshdesk.Connector, error) {
	return freshdesk.NewConnector(
		freshdesk.WithAuthenticatedClient(params.AuthenticatedClient),
		freshdesk.WithWorkspace(params.Workspace),
	)
}

func newSellsyConnector(
	params common.ConnectorParams,
) (*sellsy.Connector, error) {
	return sellsy.NewConnector(params)
}

func newReplyConnector(
	params common.ConnectorParams,
) (*reply.Connector, error) {
	return reply.NewConnector(params)
}

func newServiceNowConnector(
	params common.ConnectorParams,
) (*servicenow.Connector, error) {
	return servicenow.NewConnector(params)
}

func newServiceNowPKCEConnector(
	params common.ConnectorParams,
) (*servicenow.Connector, error) {
	return servicenow.NewPKCEConnector(params)
}

func newServiceNowClientCredentialsConnector(
	params common.ConnectorParams,
) (*servicenow.Connector, error) {
	return servicenow.NewClientCredentialsConnector(params)
}

func newChiliPiperConnector(
	params common.ConnectorParams,
) (*chilipiper.Connector, error) {
	return chilipiper.NewConnector(
		chilipiper.WithAuthenticatedClient(params.AuthenticatedClient),
	)
}

func newHunterConnector(
	params common.ConnectorParams,
) (*hunter.Connector, error) {
	return hunter.NewConnector(params)
}

func newInsightlyConnector(
	params common.ConnectorParams,
) (*insightly.Connector, error) {
	return insightly.NewConnector(params)
}

func newPodiumConnector(
	params common.ConnectorParams,
) (*podium.Connector, error) {
	return podium.NewConnector(params)
}

func newPhoneBurnerConnector(params common.ConnectorParams) (*phoneburner.Connector, error) {
	return phoneburner.NewConnector(params)
}

func newLemlistConnector(
	params common.ConnectorParams,
) (*lemlist.Connector, error) {
	return lemlist.NewConnector(params)
}

func newGorgiasConnector(
	params common.ConnectorParams,
) (*gorgias.Connector, error) {
	return gorgias.NewConnector(params)
}

func newGrainConnector(
	params common.ConnectorParams,
) (*grain.Connector, error) {
	return grain.NewConnector(params)
}

func newZendeskChatConnector(
	params common.ConnectorParams,
) (*zendeskchat.Connector, error) {
	return zendeskchat.NewConnector(params)
}

func newCapsuleConnector(
	params common.ConnectorParams,
) (*capsule.Connector, error) {
	return capsule.NewConnector(params)
}

func newInstantlyAIConnector(
	params common.ConnectorParams,
) (*instantlyai.Connector, error) {
	return instantlyai.NewConnector(params)
}

func newGitLabConnector(
	params common.ConnectorParams,
) (*gitlab.Connector, error) {
	return gitlab.NewConnector(params)
}

func newHelpScoutMailboxConnector(
	params common.ConnectorParams,
) (*helpscoutmailbox.Connector, error) {
	return helpscoutmailbox.NewConnector(params)
}

func newGrooveConnector(
	params common.ConnectorParams,
) (*groove.Connector, error) {
	return groove.NewConnector(params)
}

func newGustoConnector(
	params common.ConnectorParams,
) (*gusto.Connector, error) {
	return gusto.NewConnector(params)
}

func newGustoDemoConnector(
	params common.ConnectorParams,
) (*gusto.Connector, error) {
	return gusto.NewDemoConnector(params)
}

func newPinterestConnector(
	params common.ConnectorParams,
) (*pinterest.Connector, error) {
	return pinterest.NewConnector(params)
}

func newAuphanConnector(
	params common.ConnectorParams,
) (*auphan.Connector, error) {
	return auphan.NewConnector(params)
}

func newAuphanSandboxConnector(
	params common.ConnectorParams,
) (*auphan.Connector, error) {
	return auphan.NewSandboxConnector(params)
}

func newAvomaConnector(
	params common.ConnectorParams,
) (*avoma.Connector, error) {
	return avoma.NewConnector(params)
}

func newFirefliesConnector(
	params common.ConnectorParams,
) (*fireflies.Connector, error) {
	return fireflies.NewConnector(params)
}

func newGoogleConnector(
	params common.ConnectorParams,
) (*google.Connector, error) {
	return google.NewConnector(params)
}

func newGoogleWorkspaceDelegationConnector(
	params common.ConnectorParams,
) (*google.Connector, error) {
	return google.NewConnectorForProvider(providers.GoogleWorkspaceDelegation, params)
}

func newLeverConnector(
	params common.ConnectorParams,
) (*lever.Connector, error) {
	return lever.NewConnector(params)
}

func newOrbConnector(
	params common.ConnectorParams,
) (*orb.Connector, error) {
	return orb.NewConnector(params)
}

func newLightfieldConnector(
	params common.ConnectorParams,
) (*lightfield.Connector, error) {
	return lightfield.NewConnector(params)
}

func newClarifyConnector(
	params common.ConnectorParams,
) (*clarify.Connector, error) {
	return clarify.NewConnector(params)
}

func newBraintreeConnector(
	params common.ConnectorParams,
) (*braintree.Connector, error) {
	return braintree.NewConnector(params)
}

func newBrazeConnector(
	params common.ConnectorParams,
) (*braze.Connector, error) {
	return braze.NewConnector(params)
}

func newFastSpringConnector(params common.ConnectorParams) (*fastspring.Connector, error) {
	return fastspring.NewConnector(params)
}

func newFathomConnector(
	params common.ConnectorParams,
) (*fathom.Connector, error) {
	return fathom.NewConnector(params)
}

func newTeamleaderConnector(
	params common.ConnectorParams,
) (*teamleader.Connector, error) {
	return teamleader.NewConnector(params)
}

func newTeamworkConnector(
	params common.ConnectorParams,
) (*teamwork.Connector, error) {
	return teamwork.NewConnector(params)
}

func newCampaignMonitorConnector(
	params common.ConnectorParams,
) (*campaignmonitor.Connector, error) {
	return campaignmonitor.NewConnector(params)
}

func newNetsuiteConnector(
	params common.ConnectorParams,
) (*netsuite.Connector, error) {
	return netsuite.NewConnector(params)
}

func newNetsuiteM2MConnector(
	params common.ConnectorParams,
) (*netsuitem2m.Connector, error) {
	return netsuitem2m.NewConnector(params)
}

func newSeismicConnector(
	params common.ConnectorParams,
) (*seismic.Connector, error) {
	return seismic.NewConnector(params)
}

func newSendGridConnector(
	params common.ConnectorParams,
) (*sendgrid.Connector, error) {
	return sendgrid.NewConnector(params)
}

func newXeroConnector(
	params common.ConnectorParams,
) (*xero.Connector, error) {
	return xero.NewConnector(params)
}

func newBreezyConnector(
	params common.ConnectorParams,
) (*breezy.Connector, error) {
	return breezy.NewConnector(params)
}

func newBreakcoldConnector(
	params common.ConnectorParams,
) (*breakcold.Connector, error) {
	return breakcold.NewConnector(params)
}

func newPylonConnector(
	params common.ConnectorParams,
) (*pylon.Connector, error) {
	return pylon.NewConnector(params)
}

func newBambooHRConnector(
	params common.ConnectorParams,
) (*bamboohr.Connector, error) {
	return bamboohr.NewConnector(params)
}

func newBlackbaudConnector(
	params common.ConnectorParams,
) (*blackbaud.Connector, error) {
	return blackbaud.NewConnector(params)
}

func newHighLevelStandardConnector(
	params common.ConnectorParams,
) (*highlevelstandard.Connector, error) {
	return highlevelstandard.NewConnector(params)
}

func newHighLevelWhiteLabelConnector(
	params common.ConnectorParams,
) (*highlevelwhitelabel.Connector, error) {
	return highlevelwhitelabel.NewConnector(params)
}

func newSageIntacctConnector(
	params common.ConnectorParams,
) (*sageintacct.Connector, error) {
	return sageintacct.NewConnector(params)
}

func newSageIntacctClientCredentialsConnector(
	params common.ConnectorParams,
) (*sageintacct.Connector, error) {
	return sageintacct.NewConnectorForProvider(providers.SageIntacctClientCredentials, params)
}

func newLinearConnector(
	params common.ConnectorParams,
) (*linear.Connector, error) {
	return linear.NewConnector(params)
}

func newLinkedInConnector(
	params common.ConnectorParams,
) (*linkedin.Connector, error) {
	return linkedin.NewConnector(params)
}

func newLivestormConnector(
	params common.ConnectorParams,
) (*livestorm.Connector, error) {
	return livestorm.NewConnector(params)
}

func newLobConnector(
	params common.ConnectorParams,
) (*lob.Connector, error) {
	return lob.NewConnector(params)
}

func newBitBucketConnector(
	params common.ConnectorParams,
) (*bitbucket.Connector, error) {
	return bitbucket.NewConnector(params)
}

func newAmplitudeConnector(
	params common.ConnectorParams,
) (*amplitude.Connector, error) {
	return amplitude.NewConnector(params)
}

func newCalendlyConnector(
	params common.ConnectorParams,
) (*calendly.Connector, error) {
	return calendly.NewConnector(params)
}

func newPaddleConnector(
	params common.ConnectorParams,
) (*paddle.Connector, error) {
	return paddle.NewConnector(params)
}

func newJobberConnector(
	params common.ConnectorParams,
) (*jobber.Connector, error) {
	return jobber.NewConnector(params)
}

func newJumpConnector(
	params common.ConnectorParams,
) (*jump.Connector, error) {
	return jump.NewConnector(params)
}

func newJustCallConnector(
	params common.ConnectorParams,
) (*justcall.Connector, error) {
	return justcall.NewConnector(params)
}

func newChorusConnector(
	params common.ConnectorParams,
) (*chorus.Connector, error) {
	return chorus.NewConnector(params)
}

func newCirclebackConnector(
	params common.ConnectorParams,
) (*circleback.Connector, error) {
	return circleback.NewConnector(params)
}

func newWebexConnector(
	params common.ConnectorParams,
) (*webex.Connector, error) {
	return webex.NewConnector(params)
}

func newWebflowConnector(
	params common.ConnectorParams,
) (*webflow.Connector, error) {
	return webflow.NewConnector(params)
}

func newChargebeeConnector(
	params common.ConnectorParams,
) (*chargebee.Connector, error) {
	return chargebee.NewConnector(params)
}

func newLoxoConnector(
	params common.ConnectorParams,
) (*loxo.Connector, error) {
	return loxo.NewConnector(params)
}

func newMailgunConnector(
	params common.ConnectorParams,
) (*mailgun.Connector, error) {
	return mailgun.NewConnector(params)
}

func newSnapchatAdsConnector(
	params common.ConnectorParams,
) (*snapchatads.Connector, error) {
	return snapchatads.NewConnector(params)
}

func newOutplayConnector(
	params common.ConnectorParams,
) (*outplay.Connector, error) {
	return outplay.NewConnector(params)
}

func newHappyFoxConnector(
	params common.ConnectorParams,
) (*happyfox.Connector, error) {
	return happyfox.NewConnector(params)
}

func newSnowflakeConnector(
	params common.ConnectorParams,
) (*snowflake.Connector, error) {
	return snowflake.NewConnector(params)
}

func newBigQueryConnector(
	params common.ConnectorParams,
) (*bigquery.Connector, error) {
	return bigquery.NewConnector(params)
}

func newAircallConnector(
	params common.ConnectorParams,
) (*aircall.Connector, error) {
	return aircall.NewConnector(params)
}

func newSolarWindsConnector(params common.ConnectorParams) (*solarwinds.Connector, error) {
	return solarwinds.NewConnector(params)
}

func newRampConnector(params common.ConnectorParams) (*ramp.Connector, error) {
	return ramp.NewConnector(params)
}

func newRampDemoConnector(params common.ConnectorParams) (*ramp.Connector, error) {
	return ramp.NewDemoConnector(params)
}

func newRecurlyConnector(params common.ConnectorParams) (*recurly.Connector, error) {
	return recurly.NewConnector(params)
}

func newRevenueCatConnector(params common.ConnectorParams) (*revenuecat.Connector, error) {
	return revenuecat.NewConnector(params)
}

func newAcuitySchedulingConnector(
	params common.ConnectorParams,
) (*acuityscheduling.Connector, error) {
	return acuityscheduling.NewConnector(params)
}

func newAccuLynxConnector(params common.ConnectorParams) (*acculynx.Connector, error) {
	return acculynx.NewConnector(params)
}

func newShopifyConnector(
	params common.ConnectorParams,
) (*shopify.Connector, error) {
	return shopify.NewConnector(params)
}

func newKaseyaVSAXConnector(
	params common.ConnectorParams,
) (*kaseyavsax.Connector, error) {
	return kaseyavsax.NewConnector(params)
}

func newG2Connector(params common.ConnectorParams) (*g2.Connector, error) {
	return g2.NewConnector(params)
}

func newRingCentral(params common.ConnectorParams) (*ringcentral.Connector, error) {
	return ringcentral.NewConnector(params)
}

func newQuickbooksConnector(params common.ConnectorParams) (*quickbooks.Connector, error) {
	return quickbooks.NewConnector(params)
}

func newQuickbooksSandboxConnector(params common.ConnectorParams) (*quickbooks.Connector, error) {
	return quickbooks.NewSandboxConnector(params)
}

func newDropboxConnector(params common.ConnectorParams) (*dropbox.Connector, error) {
	return dropbox.NewConnector(params)
}

func newDropboxSignConnector(params common.ConnectorParams) (*dropboxsign.Connector, error) {
	return dropboxsign.NewConnector(params)
}

func newSuperSendConnector(params common.ConnectorParams) (*supersend.Connector, error) {
	return supersend.NewConnector(params)
}

func newSurveyMonkeyConnector(params common.ConnectorParams) (*surveymonkey.Connector, error) {
	return surveymonkey.NewConnector(params)
}

func newCallRail(params common.ConnectorParams) (*callrail.Connector, error) {
	return callrail.NewConnector(params)
}

func newSalesfinityConnector(params common.ConnectorParams) (*salesfinity.Connector, error) {
	return salesfinity.NewConnector(params)
}

func newSlackBotConnector(params common.ConnectorParams) (*slack.Connector, error) {
	return slack.NewBotConnector(params)
}

func newSlackUserConnector(params common.ConnectorParams) (*slack.Connector, error) {
	return slack.NewUserConnector(params)
}

func newDevRevConnector(params common.ConnectorParams) (*devrev.Connector, error) {
	return devrev.NewConnector(params)
}

func newTalkdeskConnector(params common.ConnectorParams) (*talkdesk.Connector, error) {
	return talkdesk.NewConnector(params)
}

func newGranolaConnector(params common.ConnectorParams) (*granola.Connector, error) {
	return granola.NewConnector(params)
}

func newHousecallProConnector(params common.ConnectorParams) (*housecallpro.Connector, error) {
	return housecallpro.NewConnector(params)
}

func newBentleyConnector(params common.ConnectorParams) (*bentley.Connector, error) {
	return bentley.NewConnector(params)
}

func newFourFourConnector(params common.ConnectorParams) (*fourfour.Connector, error) {
	return fourfour.NewConnector(params)
}

func newChargeOver(params common.ConnectorParams) (*chargeover.Connector, error) {
	return chargeover.NewConnector(params)
}

func newProcoreConnector(params common.ConnectorParams) (*procore.Connector, error) {
	return procore.NewConnector(params)
}

func newProcoreSandboxConnector(params common.ConnectorParams) (*procore.Connector, error) {
	return procore.NewSandboxConnector(params)
}

func newGoToConnector(params common.ConnectorParams) (*gotoconn.Connector, error) {
	return gotoconn.NewConnector(params)
}

func newSquareConnector(params common.ConnectorParams) (*square.Connector, error) {
	return square.NewConnector(params)
}

func newSquareSandboxConnector(params common.ConnectorParams) (*square.Connector, error) {
	return square.NewSandboxConnector(params)
}

func newZoomInfoConnector(params common.ConnectorParams) (*zoominfo.Connector, error) {
	return zoominfo.NewConnector(params)
}
