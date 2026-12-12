package meeting

import (
	"strings"

	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/filters"
	mapping "github.com/amp-labs/connectors/scripts/openapi/internal/api/map"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/output"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/pipeline"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/reducers"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
	"github.com/amp-labs/connectors/scripts/openapi/internal/core"
	"github.com/amp-labs/connectors/scripts/openapi/zoom/internal/files"
)

const (
	tagSelfUser = "self-user"
	tagAllUsers = "all-users"
)

var (
	allowedEndpoints = filters.NewRules( // nolint:gochecknoglobals
		"/archive_files",
		"/devices/groups",
		"/devices",
		"/meetings/meeting_summaries",
		"/report/billing",
		"/report/activities",
		"/sip_phones/phones",
		"/tracking_fields",
		"/h323/devices",
		"/users/{userId}/recordings",
		"/users/{userId}/meetings",
		"/users/{userId}/upcoming_meetings",
		"/report/users/{userId}/meetings",
		"/users/{userId}/meeting_templates",
		"/users/{userId}/tsp",
		"/users/{userId}/webinars",
		"/report/users",
		"/report/cloud_recording",
		"/report/operationlogs",
		"/report/meeting_activities",
		"/report/telephone",
		"/report/upcoming_events",
	)

	objectEndpoints = core.NewTrackedMap(map[string]string{ // nolint:gochecknoglobals
		"/devices/groups":             "device_groups",
		"/meetings/meeting_summaries": "meeting_summaries",
		"/report/billing":             "billing_report",
		"/report/activities":          "activity_logs",
		"/h323/devices":               "h323_devices",
		// Meeting reports is the primary endpoint for retrieving meeting instances
		// within a specified time window for a given user.
		// https://developers.zoom.us/docs/api/meetings/#tag/reports/get/report/users/%7BuserId%7D/meetings
		"/report/users/{userId}/meetings": "meeting_instances",
		"/report/users":                   "users_report",
		"/report/cloud_recording":         "recording_reports",
		"/report/operationlogs":           "operation_logs",
		"/report/meeting_activities":      "meeting_activities",
		"/report/telephone":               "telephone_reports",
		"/report/upcoming_events":         "upcoming_events",
		"/users/{userId}/tsp":             "tsp_accounts",
	})

	displayNameOverride = core.NewTrackedMap(map[string]string{ // nolint:gochecknoglobals
		"/h323/devices": "H.323/SIP Devices",
	})
)

func Objects() pipeline.Pipeline[spec.Schema] {
	extractor, err := files.MeetingFile.Extractor()
	goutils.MustBeNil(err)

	getSchemas, err := extractor.ExtractListSchemas(api.GET,
		api.List.WithAutoSelectArrayItems(),
	)
	goutils.MustBeNil(err)

	pipe := pipeline.NewSchemaPipe(getSchemas).
		Filter(filters.KeepWithPath(
			filters.NewAllowPathStrategy(allowedEndpoints),
		)).
		Map(mapping.ObjectNameOverride(objectEndpoints)).
		Reduce(reducers.ShortestNameFromUrl).
		Reduce(endpointsWithRequiredUserId).
		Map(mapping.DisplayNameFromObjectName).
		Map(mapping.DisplayNameFormat(
			mapping.CamelCaseToSpaceSeparated,
			mapping.CapitalizeFirstLetterEveryWord,
		)).
		Map(mapping.DisplayNameOverride(displayNameOverride)).
		Map(displayNameForUserBasedSchema)

	output.PrintUnusedRules("meeting/allowedEndpoints", allowedEndpoints)
	output.PrintRedundantKeys("meeting/objectEndpoints", objectEndpoints)
	output.PrintRedundantKeys("meeting/displayNameOverride", displayNameOverride)

	return pipe
}

func endpointsWithRequiredUserId(schemas []spec.Schema) []spec.Schema {
	result := make([]spec.Schema, 0, len(schemas))
	for _, schema := range schemas {
		if strings.Contains(schema.UrlPath, "{userId}") {
			schemaForAccounts := schema.Clone()
			schemaForSelf := schema.Clone()

			if schema.UrlPath == "/report/users/{userId}/meetings" {
				// Endpoint meeting reports does not support "me" user alias.
				// Therefore, {userId} will be preserved and not overridden.
			} else {
				schemaForSelf.UrlPath = strings.ReplaceAll(schemaForSelf.UrlPath, "{userId}", "me")
			}

			schemaForSelf.Tags.AddOne(tagSelfUser)

			schemaForAccounts.ObjectName = "AMPERSAND-all_" + schemaForAccounts.ObjectName
			schemaForAccounts.Tags.AddOne(tagAllUsers)

			result = append(result, schemaForAccounts, schemaForSelf)
		} else {
			result = append(result, schema)
		}
	}

	return result
}

func displayNameForUserBasedSchema(schema spec.Schema) spec.Schema {
	if schema.Tags.Has(tagSelfUser) {
		// Ex: "My Meetings"
		schema.DisplayName = "My " + schema.DisplayName
	}

	if schema.Tags.Has(tagAllUsers) {
		// Ex: "Account Meetings Report" becomes "All Meetings Report"
		name, _ := strings.CutPrefix(schema.DisplayName, "Ampersand ")
		schema.DisplayName = name
	}

	return schema
}
