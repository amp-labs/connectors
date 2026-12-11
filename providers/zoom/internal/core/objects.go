package core

import (
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/zoom/internal/metadata"
)

// FieldUserId is the field name used to store the ID of the user from whom
// a record was retrieved. It is injected into ReadResult.Data[*].Fields for
// records belonging to ObjectCategoryAllUsers to preserve their source
// user context in the aggregated result.
const FieldUserId = "AMPERSAND-userId"

var (
	ObjectNameContactGroup      = "contact_groups"     // nolint: gochecknoglobals
	ObjectNameActivityLogs      = "activity_logs"      // nolint: gochecknoglobals
	ObjectNameDeviceGroups      = "device_groups"      // nolint: gochecknoglobals
	ObjectNameMeetingActivities = "meeting_activities" // nolint: gochecknoglobals
	ObjectNameOperationLogs     = "operation_logs"     // nolint: gochecknoglobals
	ObjectNameRecordingReports  = "recording_reports"  // nolint: gochecknoglobals
	ObjectNameUpcomingEvents    = "upcoming_events"    // nolint: gochecknoglobals
	ObjectNameTelephoneReports  = "telephone_reports"  // nolint: gochecknoglobals
	ObjectNameUser              = "users"              // nolint: gochecknoglobals
	ObjectNameGroup             = "groups"             // nolint: gochecknoglobals
	ObjectNameTrackingField     = "tracking_fields"    // nolint: gochecknoglobals
	ObjectNameDevice            = "devices"            // nolint: gochecknoglobals
	ObjectNameH322Device        = "h323_devices"       // nolint: gochecknoglobals
)

// UserScopedObject holds the object names for the two supported retrieval
// modes of a user-scoped Zoom resource:
//   - the current user (Self)
//   - and all users in the account (All).
type UserScopedObject struct {
	Self string
	All  string
}

func (o UserScopedObject) Equals(objectName string) bool {
	return o.All == objectName || o.Self == objectName
}

// nolint:gochecknoglobals
var (
	ObjectNameMeetingTemplates = UserScopedObject{Self: "meeting_templates", All: "AMPERSAND-all_meeting_templates"}
	ObjectNameMeetings         = UserScopedObject{Self: "meetings", All: "AMPERSAND-all_meetings"}
	ObjectNameMeetingInstances = UserScopedObject{Self: "meeting_instances", All: "AMPERSAND-all_meeting_instances"}
	ObjectNameRecordings       = UserScopedObject{Self: "recordings", All: "AMPERSAND-all_recordings"}
	ObjectNameTsp              = UserScopedObject{Self: "tsp_accounts", All: "AMPERSAND-all_tsp_accounts"}
	ObjectNameUpcomingMeetings = UserScopedObject{Self: "upcoming_meetings", All: "AMPERSAND-all_upcoming_meetings"}
	ObjectNameWebinars         = UserScopedObject{Self: "webinars", All: "AMPERSAND-all_webinars"}

	// ObjectCategoryAllUsers contains connector-defined object categories
	// that aggregate records across all users in a Zoom account.
	// These objects do not correspond to distinct endpoints in the Zoom API.
	// Instead, they represent connector-level abstractions that combine records retrieved for individual users.
	ObjectCategoryAllUsers = datautils.NewSetFromList([]string{
		ObjectNameMeetingTemplates.All,
		ObjectNameMeetings.All,
		ObjectNameMeetingInstances.All,
		ObjectNameRecordings.All,
		ObjectNameTsp.All,
		ObjectNameUpcomingMeetings.All,
		ObjectNameWebinars.All,
	})
)

var (
	SupportedObjectsByRead  = metadata.Catalog.Objects.KeySet()  // nolint: gochecknoglobals
	SupportedObjectsByWrite = objectNameToWritePath.Map.KeySet() // nolint: gochecknoglobals
)
