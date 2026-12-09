// Extracts list endpoint schemas from the BambooHR OpenAPI spec and writes
// providers/bamboohr/metadata/objectsMetadata.json.gz.
package main

import (
	"strings"

	"github.com/amp-labs/connectors/internal/goutils"
	"github.com/amp-labs/connectors/scripts/openapi/bamboohr/internal/files"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/filters"
	mapping "github.com/amp-labs/connectors/scripts/openapi/internal/api/map"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/output"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/pipeline"
	"github.com/amp-labs/connectors/scripts/openapi/internal/api/spec"
)

// Supported GET collection endpoints for the deep connector (expand over time).
//
//nolint:gochecknoglobals
var objectNameByPath = map[string]string{
	"/api/v1/employees":                         "employees",
	"/api/v1/time-off/requests":                 "time-off/requests",
	"/api/v1/applicant_tracking/jobs":           "applicant_tracking/jobs",
	"/api/v1/applicant_tracking/applications":   "applicant_tracking/applications",
	"/api/v1/applicant_tracking/locations":      "applicant_tracking/locations",
	"/api/v1/applicant_tracking/statuses":       "applicant_tracking/statuses",
	"/api/v1/applicant_tracking/hiring_leads":   "applicant_tracking/hiring_leads",
	"/api/v1/meta/fields":                       "meta/fields",
	"/api/v1/meta/lists":                        "meta/lists",
	"/api/v1/meta/tables":                       "meta/tables",
	"/api/v1/meta/time_off/policies":            "meta/time_off/policies",
	"/api/v1/time-tracking/projects":            "time-tracking/projects",
	"/api/v1/hris/custom-fields":                "hris/custom-fields",
	"/api/v1/hris/custom-tables":                "hris/custom-tables",
	"/api/v1/hris/org/locations":                "hris/org/locations",
	"/api/v1/calendar-events":                   "calendar-events",
	"/api/v1/new-hire-packets":                  "new-hire-packets",
	"/api/v1/holidays":                          "holidays",
	"/api/v1/scheduling/schedules":              "scheduling/schedules",
	"/api/v1/scheduling/shifts":                 "scheduling/shifts",
	"/api/v1/time-tracking/break-policies":      "time-tracking/break-policies",
	"/api/v1/time-tracking/clock-entries":       "time-tracking/clock-entries",
	"/api/v1/time-tracking/configurations":      "time-tracking/configurations",
	"/api/v1/time-tracking/hour-entries":        "time-tracking/hour-entries",
	"/api/v1/time-tracking/shift-differentials": "time-tracking/shift-differentials",
	"/api/v1/alert-configurations":              "alert-configurations",
}

//nolint:gochecknoglobals
var displayNameOverrides = map[string]string{
	"employees":                         "Employees",
	"time-off/requests":                 "Time Off Requests",
	"applicant_tracking/jobs":           "Job Openings",
	"applicant_tracking/applications":   "Applications",
	"applicant_tracking/locations":      "Locations",
	"applicant_tracking/statuses":       "Application Statuses",
	"applicant_tracking/hiring_leads":   "Hiring Leads",
	"meta/fields":                       "Fields",
	"meta/lists":                        "Lists",
	"meta/tables":                       "Tables",
	"meta/time_off/policies":            "Time Off Policies",
	"time-tracking/projects":            "Time Tracking Projects",
	"hris/custom-fields":                "Custom Fields",
	"hris/custom-tables":                "Custom Tables",
	"hris/org/locations":                "Org Locations",
	"calendar-events":                   "Calendar Events",
	"new-hire-packets":                  "New Hire Packets",
	"holidays":                          "Holidays",
	"scheduling/schedules":              "Schedules",
	"scheduling/shifts":                 "Shifts",
	"time-tracking/break-policies":      "Break Policies",
	"time-tracking/clock-entries":       "Clock Entries",
	"time-tracking/configurations":      "Time Tracking Configurations",
	"time-tracking/hour-entries":        "Hour Entries",
	"time-tracking/shift-differentials": "Shift Differentials",
	"alert-configurations":              "Alert Configurations",
}

func main() {
	readObjects := filters.NewRules(pathsOf(objectNameByPath)...)

	extractor, err := files.OpenApiFile.Extractor()
	goutils.MustBeNil(err)

	getSchemas, err := extractor.ExtractListSchemas(api.GET)
	goutils.MustBeNil(err)

	pipe := pipeline.NewSchemaPipe(getSchemas).
		Filter(filters.KeepWithPath(filters.AndPathMatcher{
			filters.NoIdPath{}, filters.NewAllowPathStrategy(readObjects),
		})).
		Map(setObjectName).
		Map(pathWithoutAPIVersion).
		Map(displayNameOverride).
		Map(mapping.Fields(func(field spec.Field) spec.Field {
			field.DisplayName = strings.ReplaceAll(field.Name, "_", " ")

			return field
		}))

	output.PrintUnusedRules("readObjects", readObjects)

	goutils.MustBeNil(output.WriteZippedMetadata(files.OutputDir, pipe,
		output.WithManualObjects(files.ManualObjects)))
	goutils.MustBeNil(output.WriteQueryParamStats(files.OutputDir, pipe))
	goutils.MustBeNil(output.WriteEndpoints(files.OutputDir, &pipe, nil, nil, nil))
}

func pathsOf(m map[string]string) []string {
	paths := make([]string, 0, len(m))
	for path := range m {
		paths = append(paths, path)
	}

	return paths
}

func setObjectName(schema spec.Schema) spec.Schema {
	if name, ok := objectNameByPath[schema.UrlPath]; ok {
		schema.ObjectName = name
	}

	return schema
}

func pathWithoutAPIVersion(schema spec.Schema) spec.Schema {
	trimmed, ok := strings.CutPrefix(schema.UrlPath, "/api/v1")
	if !ok {
		return schema
	}

	if trimmed == "" {
		schema.UrlPath = "/"

		return schema
	}

	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}

	schema.UrlPath = trimmed

	return schema
}

func displayNameOverride(schema spec.Schema) spec.Schema {
	if name, ok := displayNameOverrides[schema.ObjectName]; ok {
		schema.DisplayName = name
	}

	return schema
}
