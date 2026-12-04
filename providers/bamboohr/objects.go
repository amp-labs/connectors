package bamboohr

import "github.com/amp-labs/connectors/internal/datautils"

// Object names for read routing (match objectsMetadata keys).
const (
	objectAlertConfigurations            = "alert-configurations"
	objectApplicantTrackingApplications  = "applicant_tracking/applications"
	objectApplicantTrackingHiringLeads   = "applicant_tracking/hiring_leads"
	objectApplicantTrackingJobs          = "applicant_tracking/jobs"
	objectApplicantTrackingLocations     = "applicant_tracking/locations"
	objectApplicantTrackingStatuses      = "applicant_tracking/statuses"
	objectCalendarEvents                 = "calendar-events"
	objectCompensationPlanningCycles     = "compensation/planning_cycles"
	objectEmployees                      = "employees"
	objectHolidays                       = "holidays"
	objectHRISCustomFields               = "hris/custom-fields"
	objectHRISCustomTables               = "hris/custom-tables"
	objectHRISOrgLocations               = "hris/org/locations"
	objectMetaFields                     = "meta/fields"
	objectMetaLists                      = "meta/lists"
	objectMetaTables                     = "meta/tables"
	objectMetaTimeOffPolicies            = "meta/time_off/policies"
	objectNewHirePackets                 = "new-hire-packets"
	objectSchedulingSchedules            = "scheduling/schedules"
	objectSchedulingShifts               = "scheduling/shifts"
	objectTimeOffRequests                = "time-off/requests"
	objectTimeTrackingBreakPolicies      = "time-tracking/break-policies"
	objectTimeTrackingClockEntries       = "time-tracking/clock-entries"
	objectTimeTrackingConfigurations     = "time-tracking/configurations"
	objectTimeTrackingHourEntries        = "time-tracking/hour-entries"
	objectTimeTrackingProjects           = "time-tracking/projects"
	objectTimeTrackingShiftDifferentials = "time-tracking/shift-differentials"
	objectTrainingCategory               = "training/category"
	objectTrainingType                   = "training/type"
)

//nolint:gochecknoglobals
var supportedReadObjects = datautils.NewStringSet(
	objectApplicantTrackingApplications,
	objectApplicantTrackingHiringLeads,
	objectApplicantTrackingJobs,
	objectApplicantTrackingLocations,
	objectApplicantTrackingStatuses,
	objectCalendarEvents,
	objectEmployees,
	objectHRISCustomFields,
	objectHRISCustomTables,
	objectHRISOrgLocations,
	objectMetaFields,
	objectMetaLists,
	objectMetaTables,
	objectMetaTimeOffPolicies,
	objectNewHirePackets,
	objectTimeOffRequests,
	objectTimeTrackingProjects,
	objectHolidays,
	objectSchedulingSchedules,
	objectSchedulingShifts,
	objectTimeTrackingBreakPolicies,
	objectTimeTrackingClockEntries,
	objectTimeTrackingConfigurations,
	objectTimeTrackingHourEntries,
	objectTimeTrackingShiftDifferentials,
	objectTrainingCategory,
	objectTrainingType,
	objectAlertConfigurations,
)

//nolint:gochecknoglobals
var pageNumberReadObjects = datautils.NewStringSet(
	objectApplicantTrackingApplications,
	objectCalendarEvents,
	objectHRISCustomFields,
	objectHRISCustomTables,
	objectHRISOrgLocations,
	objectNewHirePackets,
	objectTimeOffRequests,
	objectTimeTrackingProjects,
	objectHolidays,
	objectSchedulingSchedules,
	objectSchedulingShifts,
	objectTimeTrackingClockEntries,
	objectTimeTrackingConfigurations,
	objectTimeTrackingHourEntries,
	objectTimeTrackingShiftDifferentials,
)

//nolint:gochecknoglobals
var pageSizeReadObjects = datautils.NewStringSet(
	objectCalendarEvents,
	objectHRISCustomFields,
	objectHRISCustomTables,
	objectHRISOrgLocations,
	objectNewHirePackets,
	objectTimeOffRequests,
	objectTimeTrackingProjects,
	objectHolidays,
	objectSchedulingSchedules,
	objectSchedulingShifts,
	objectTimeTrackingClockEntries,
	objectTimeTrackingConfigurations,
	objectTimeTrackingHourEntries,
	objectTimeTrackingShiftDifferentials,
)

//nolint:gochecknoglobals
var cursorReadObjects = datautils.NewStringSet(
	objectEmployees,
)

// readRecordsArrayKeys maps object name to the JSON field holding list records.
// Empty string means the root response is the record or a keyed object (see keyedObjectRead).
//
//nolint:gochecknoglobals
var readRecordsArrayKeys = datautils.NewDefaultMap(map[string]string{
	objectEmployees:                      "data",
	objectTimeOffRequests:                "data",
	objectHolidays:                       "data",
	objectSchedulingSchedules:            "data",
	objectSchedulingShifts:               "data",
	objectTimeTrackingBreakPolicies:      "data",
	objectTimeTrackingClockEntries:       "data",
	objectTimeTrackingConfigurations:     "data",
	objectTimeTrackingHourEntries:        "data",
	objectTimeTrackingShiftDifferentials: "data",
}, func(string) string {
	return ""
})

func readRecordsArrayKey(objectName string) string {
	return readRecordsArrayKeys.Get(objectName)
}
