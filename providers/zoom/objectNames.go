package zoom

import (
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

var incrementalObjects = datautils.NewSet( //nolint:gochecknoglobals
	"archive_files",
	"meeting_summaries",
	core.ObjectNameMeetingActivities,
	core.ObjectNameOperationLogs,
	core.ObjectNameRecordingReports,
	core.ObjectNameTelephoneReports,
	core.ObjectNameUpcomingEvents,
	"users_report",
	// User scoped objects.
	core.ObjectNameMeetings.All,
	core.ObjectNameMeetings.Self,
	core.ObjectNameMeetingInstances.All,
	core.ObjectNameMeetingInstances.Self,
	core.ObjectNameRecordings.All,
	core.ObjectNameRecordings.Self,
)

// mandatoryDateObjects defines which objects require mandatory from/to query parameters.
// These endpoints will get default 29-day range when Since/Until are not provided.
var mandatoryDateObjects = datautils.NewSet( //nolint:gochecknoglobals
	core.ObjectNameMeetingActivities,
	core.ObjectNameOperationLogs,
	core.ObjectNameRecordingReports,
	core.ObjectNameTelephoneReports,
	core.ObjectNameUpcomingEvents,
	"users_report",
	// User scoped objects.
	core.ObjectNameMeetingInstances.All,
	core.ObjectNameMeetingInstances.Self,
	core.ObjectNameRecordings.All,
	core.ObjectNameRecordings.Self,
)

var objectNameToResponseField = map[string]string{ // nolint: gochecknoglobals
	core.ObjectNameActivityLogs:      "activity_logs",
	"archive_files":                  "meetings",
	"billing_report":                 "billing_reports",
	core.ObjectNameContactGroup:      "groups",
	"devices":                        "devices",
	core.ObjectNameDeviceGroups:      "groups",
	"groups":                         "groups",
	"h323_devices":                   "devices",
	core.ObjectNameMeetingActivities: "meeting_activity_logs",
	"meeting_summaries":              "summaries",
	core.ObjectNameOperationLogs:     "operation_logs",
	"phones":                         "phones",
	core.ObjectNameRecordingReports:  "cloud_recording_storage",
	core.ObjectNameTelephoneReports:  "telephony_usage",
	"tracking_fields":                "tracking_fields",
	core.ObjectNameUpcomingEvents:    "upcoming_events",
	"upcoming_meetings":              "meetings",
	"users":                          "users",
	"users_report":                   "users",
	"webinars":                       "webinars",
	// User scoped objects.
	core.ObjectNameMeetingTemplates.All:  "templates",
	core.ObjectNameMeetingTemplates.Self: "templates",
	core.ObjectNameMeetings.All:          "meetings",
	core.ObjectNameMeetings.Self:         "meetings",
	core.ObjectNameMeetingInstances.All:  "meetings",
	core.ObjectNameMeetingInstances.Self: "meetings",
	core.ObjectNameRecordings.All:        "meetings",
	core.ObjectNameRecordings.Self:       "meetings",
	core.ObjectNameTsp.All:               "tsp_accounts",
	core.ObjectNameTsp.Self:              "tsp_accounts",
}

var objectNameToReadResponseIdentifier = datautils.NewDefaultMap(map[string]string{ // nolint: gochecknoglobals
	core.ObjectNameActivityLogs:      "ip_address",
	core.ObjectNameContactGroup:      "group_id",
	"devices":                        "device_id",
	core.ObjectNameDeviceGroups:      "name",
	core.ObjectNameMeetingActivities: "activity_time",
	"meeting_summaries":              "meeting_id",
	core.ObjectNameOperationLogs:     "time",
	"phones":                         "phone_id",
	core.ObjectNameRecordingReports:  "date",
	core.ObjectNameTelephoneReports:  "uuid",
	// User scoped objects.
	core.ObjectNameMeetingInstances.All:  "uuid",
	core.ObjectNameMeetingInstances.Self: "uuid",
}, func(objectName string) string {
	return "id"
})

// Each object has different fields that represent the record id.
// This map is used to get the record id field for each object.
var objectNameToWriteResponseIdentifier = datautils.NewDefaultMap(map[string]string{ // nolint: gochecknoglobals
	core.ObjectNameContactGroup:  "group_id",
	core.ObjectNameDevice:        "",
	core.ObjectNameGroup:         "",
	core.ObjectNameH322Device:    "id",
	core.ObjectNameTrackingField: "id",
	core.ObjectNameUser:          "id",
},
	func(objectName string) (fieldName string) {
		return "id"
	},
)
