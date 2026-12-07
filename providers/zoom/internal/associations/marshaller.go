package associations

import (
	"context"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

const (
	MeetingParticipants = "participants"
	MeetingTranscript   = "transcript"
	MeetingSummary      = "summary"
)

// CreateDataMarshallerWithAssociations creates a marshaller that hydrates with Meetings associations.
func CreateDataMarshallerWithAssociations(
	ctx context.Context, base *core.Base,
	objectName common.ObjectName, associatedObjects []string,
	identifier string,
) common.MarshalFromNodeFunc {
	return readhelper.ChainedMarshaller(
		readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField(identifier)),
		readhelper.HydrateAssociations(ctx, objectName, associatedObjects, lookupAssociations(base)),
	)
}

// Currently, only Meetings are supported.
func lookupAssociations(base *core.Base) readhelper.AssociationLookup {
	return func(ctx context.Context,
		object common.ObjectName,
		identifiers []readhelper.RowID,
		toObject string,
	) (map[readhelper.RowID][]common.Association, error) {
		if core.ObjectNameMeetingInstances.Equals(object.String()) {
			return meetingInstanceAssociations(ctx, toObject, base, identifiers)
		}

		return nil, readhelper.ErrAssociationLookupNotImplemented
	}
}

func meetingInstanceAssociations(ctx context.Context,
	toObject string,
	base *core.Base,
	ids []readhelper.RowID,
) (map[readhelper.RowID][]common.Association, error) {
	switch toObject {
	case MeetingParticipants:
		return meetingInstanceAssociationsToParticipants(ctx, base, ids)
	case MeetingTranscript:
		return meetingInstanceAssociationsToObject(ctx, base, ids,
			base.GetMeetingTranscriptUrl,
			func(response *common.JSONHTTPResponse) (recordItems, error) {
				// meeting_id represents a UUID of a meeting instance.
				return parseMeetingItem(response, "meeting_id")
			},
		)
	case MeetingSummary:
		return meetingInstanceAssociationsToObject(ctx, base, ids,
			base.GetMeetingSummaryUrl,
			func(response *common.JSONHTTPResponse) (recordItems, error) {
				// meeting_uuid represents a UUID of a meeting instance.
				return parseMeetingItem(response, "meeting_uuid")
			},
		)
	default:
		return nil, readhelper.ErrAssociationsUnsupported
	}
}
