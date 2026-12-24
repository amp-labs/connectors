package hubspot

import (
	"testing"

	"github.com/amp-labs/connectors/test/utils/testconn"
	"github.com/amp-labs/connectors/test/utils/testutils"
)

func TestSubscriptionEvent(t *testing.T) {
	t.Parallel()

	for _, tt := range []testconn.TestCaseSubscriptionEvent{
		{
			Name: "Unsupported event",
			Input: SubscriptionEvent{
				"subscriptionType": "someObject.creation",
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					RawEventName: "someObject.creation",
					EventType:    "create",
				},
				Err: testconn.SubscriptionEventExpectedErr{
					EventType:          nil,
					RawEventName:       nil,
					ObjectName:         testutils.StringError("subscription is not supported for the object 'someObject'"),
					Workspace:          testutils.StringError("key not found"),
					RecordId:           testutils.StringError("key not found"),
					EventTimeStampNano: testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Empty object name of the event",
			Input: SubscriptionEvent{
				"subscriptionType": "",
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType: "other",
				},
				Err: testconn.SubscriptionEventExpectedErr{
					EventType:          testutils.StringError("unexpected subscription event type: ''"),
					RawEventName:       nil,
					ObjectName:         testutils.StringError("subscription is not supported for the object ''"),
					Workspace:          testutils.StringError("key not found"),
					RecordId:           testutils.StringError("key not found"),
					EventTimeStampNano: testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Hubspot object type id is mapped to human readable object name",
			Input: SubscriptionEvent{
				"objectTypeId":     "0-1",
				"subscriptionType": "importantContacts.creation",
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:    "create",
					RawEventName: "importantContacts.creation",
					ObjectName:   "contact",
				},
				Err: testconn.SubscriptionEventExpectedErr{
					EventType:          nil,
					RawEventName:       nil,
					ObjectName:         nil,
					Workspace:          testutils.StringError("key not found"),
					RecordId:           testutils.StringError("key not found"),
					EventTimeStampNano: testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Contact creation event",
			Input: SubscriptionEvent{
				"subscriptionType": "contact.creation",
				"objectId":         123,
				"occurredAt":       1625097600000,
				"portalId":         101,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "create",
					RawEventName:       "contact.creation",
					ObjectName:         "contact",
					RecordId:           "123",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
			}},
		},
		{
			Name: "Contact property change event",
			Input: SubscriptionEvent{
				"subscriptionType": "contact.propertyChange",
				"objectId":         456,
				"propertyName":     "email",
				"portalId":         101,
				"occurredAt":       1625097600000,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "update",
					RawEventName:       "contact.propertyChange",
					ObjectName:         "contact",
					RecordId:           "456",
					Workspace:          "101",
					UpdatedFields:      []string{"email"},
					EventTimeStampNano: 1625097600000000000,
				},
			}},
		},
		{
			Name: "Contact deletion event",
			Input: SubscriptionEvent{
				"subscriptionType": "contact.deletion",
				"objectId":         789,
				"portalId":         101,
				"occurredAt":       1625097600000,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "delete",
					RawEventName:       "contact.deletion",
					ObjectName:         "contact",
					Workspace:          "101",
					RecordId:           "789",
					EventTimeStampNano: 1625097600000000000,
				},
			}},
		},
		{
			Name: "Generic association event is named after the object it starts from",
			Input: SubscriptionEvent{
				"subscriptionType": "object.associationChange",
				"associationType":  "DEAL_TO_EMAIL",
				"fromObjectTypeId": "0-3",
				"toObjectTypeId":   "0-49",
				"portalId":         101,
				"occurredAt":       1625097600000,
				"fromObjectId":     123,
				"toObjectId":       456,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "associationUpdate",
					RawEventName:       "object.associationChange",
					ObjectName:         "deal",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
				Err: testconn.SubscriptionEventExpectedErr{
					RecordId: testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Generic association event in the opposite direction",
			Input: SubscriptionEvent{
				"subscriptionType": "object.associationChange",
				"associationType":  "EMAIL_TO_DEAL",
				"fromObjectTypeId": "0-49",
				"toObjectTypeId":   "0-3",
				"portalId":         101,
				"occurredAt":       1625097600000,
				"fromObjectId":     123,
				"toObjectId":       456,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "associationUpdate",
					RawEventName:       "object.associationChange",
					ObjectName:         "email",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
				Err: testconn.SubscriptionEventExpectedErr{
					RecordId: testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Generic association event from an unknown object type",
			Input: SubscriptionEvent{
				"subscriptionType": "object.associationChange",
				"associationType":  "ORDER_TO_COMPANY",
				"fromObjectTypeId": "0-123",
				"toObjectTypeId":   "0-2",
				"portalId":         101,
				"occurredAt":       1625097600000,
				"fromObjectId":     123,
				"toObjectId":       456,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "associationUpdate",
					RawEventName:       "object.associationChange",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
				Err: testconn.SubscriptionEventExpectedErr{
					ObjectName: testutils.StringError("subscription is not supported for the object '0-123'"),
					RecordId:   testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Generic association event without fromObjectTypeId",
			Input: SubscriptionEvent{
				"subscriptionType": "object.associationChange",
				"portalId":         101,
				"occurredAt":       1625097600000,
				"fromObjectId":     123,
				"toObjectId":       456,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "associationUpdate",
					RawEventName:       "object.associationChange",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
				Err: testconn.SubscriptionEventExpectedErr{
					ObjectName: testutils.StringError("subscription is not supported for the object 'object'"),
					RecordId:   testutils.StringError("key not found"),
				},
			}},
		},
		{
			Name: "Object specific association event is named after its event prefix",
			Input: SubscriptionEvent{
				"subscriptionType": "contact.associationChange",
				"associationType":  "CONTACT_TO_COMPANY",
				"portalId":         101,
				"occurredAt":       1625097600000,
				"fromObjectId":     123,
				"toObjectId":       456,
			},
			Expected: []testconn.SubscriptionEventExpected{{
				Data: testconn.SubscriptionEventExpectedData{
					EventType:          "associationUpdate",
					RawEventName:       "contact.associationChange",
					ObjectName:         "contact",
					Workspace:          "101",
					EventTimeStampNano: 1625097600000000000,
				},
				Err: testconn.SubscriptionEventExpectedErr{
					RecordId: testutils.StringError("key not found"),
				},
			}},
		},
	} {
		t.Run(tt.Name, func(t *testing.T) {
			tt.Run(t)
		})
	}
}
