// nolint:revive,godoclint
package common

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/amp-labs/connectors/internal/datautils"
)

var (
	// ErrAccessToken is a token which isn't valid.
	ErrAccessToken error = newClassedErr("access token invalid", ErrorClassAuthInvalidated)

	// ErrApiDisabled means a customer didn't enable this API on their SaaS instance.
	ErrApiDisabled error = newClassedErr("API disabled", ErrorClassAPIDisabled)

	// ErrForbidden means the user doesn't have access to this resource.
	ErrForbidden error = newClassedErr("forbidden", ErrorClassForbidden)

	// ErrInvalidSessionId means the session ID is invalid.
	ErrInvalidSessionId = errors.New("invalid session id")

	// ErrUnableToLockRow means the resource couldn't be locked.
	ErrUnableToLockRow = errors.New("unable to lock row")

	// ErrInvalidGrant means the OAuth grant is invalid.
	ErrInvalidGrant error = newClassedErr("invalid grant", ErrorClassAuthInvalidated)

	// ErrLimitExceeded means a quota limit was exceeded.
	ErrLimitExceeded error = newClassedErr("request limit exceeded", ErrorClassRateLimited)

	// ErrRetryable represents a temporary error. Can retry.
	ErrRetryable error = newClassedErr("retryable error", ErrorClassRetryable)

	// ErrCaller represents non-retryable errors caused by bad input from the caller.
	ErrCaller error = newClassedErr("caller error", ErrorClassBadRequest)

	// ErrServer represents errors caused by something on the provider's side
	// (any 5xx). Retryable: most 5xx responses are transient.
	ErrServer error = newClassedErr("server error", ErrorClassProvider5xx)

	// ErrServerNonRetryable represents a 5xx response that a connector has
	// positively identified as permanent for this request, so retrying it
	// cannot succeed.
	ErrServerNonRetryable error = newClassedErr(
		"non-retryable server error", ErrorClassProvider5xxPermanent)

	// ErrUnknown represents an unknown status code response.
	ErrUnknown error = newClassedErr("unknown error", ErrorClassUnknown)

	// ErrNotJSON is returned when a response is not JSON.
	ErrNotJSON = errors.New("response is not JSON")

	// ErrNotXML is returned when a response is not XML.
	ErrNotXML = errors.New("response is not XML")

	// ErrMissingOauthConfig is returned when the OAuth config is missing.
	ErrMissingOauthConfig = errors.New("missing OAuth config")

	// ErrMissingRefreshToken is returned when the refresh token is missing.
	ErrMissingRefreshToken = errors.New("missing refresh token")

	// ErrEmptyBaseURL is returned when the URL is relative, and the base URL is empty.
	ErrEmptyBaseURL = errors.New("empty base URL")

	// ErrNotImplemented is returned when a method is not implemented.
	ErrNotImplemented = errors.New("not implemented")

	// ErrRequestFailed is returned when the request failed.
	ErrRequestFailed = errors.New("request failed")

	// ErrParseError is returned data parsing failed.
	ErrParseError = errors.New("parse error")

	// ErrBadRequest is returned when we get a 400 response from the provider.
	ErrBadRequest error = newClassedErr("bad request", ErrorClassBadRequest)

	// ErrFieldNotFound is returned when a requested field was not found or is not
	// accessible on the object. It is a subset of ErrBadRequest.
	ErrFieldNotFound error = newClassedErr("field not found or not accessible", ErrorClassSchemaDriftField)

	// ErrConflict is returned when we get a 409 response from the provider.
	ErrConflict = errors.New("conflict")

	// ErrNotFound is returned when we get a 404 response from the provider.
	ErrNotFound = errors.New("not found")

	// ErrCursorGone is returned when a cursor used for pagination is no longer valid.
	ErrCursorGone error = newClassedErr("pagination cursor gone or expired", ErrorClassCursorGone)

	// ErrInvalidPaginationCursor is returned when the provider rejected a pagination cursor
	// as malformed/unparseable (e.g. HubSpot returning "Cannot deserialize value of type `int`
	// from String ...").
	ErrInvalidPaginationCursor error = errors.New("pagination cursor has an invalid format")

	// ErrResultsLimitExceeded is returned when a search query exceeds the provider's
	// maximum result limit (e.g., HubSpot's 10,000 record search limit).
	ErrResultsLimitExceeded error = newClassedErr("results limit exceeded", ErrorClassRateLimited)

	// ErrMissingExpectedValues is returned when response data doesn't have values expected for processing.
	ErrMissingExpectedValues = errors.New("response data is missing expected values")

	// ErrPreprocessingWritePayload is returned when request payload supplied to connector "Write" method
	// couldn't be processed. Likely, the issue is within provided WriteParams.RecordData or implementation.
	ErrPreprocessingWritePayload = errors.New("failed preprocessing write payload")

	// ErrEmptyJSONHTTPResponse is returned when the JSONHTTPResponse is nil.
	ErrEmptyJSONHTTPResponse = errors.New("empty json http response")

	// ErrFailedUnmarshalling is returned when the HTTP response cannot be unmarshalled.
	ErrFailedUnmarshalling = errors.New("json.Unmarshal failed")

	// ErrEmptyRecordIdResponse is returned when the response body doesn't have record id.
	ErrEmptyRecordIdResponse = errors.New("empty record id in response body")

	// ErrRecordDataNotJSON is returned when the record data in WriteParams is not JSON.
	ErrRecordDataNotJSON = errors.New("record data is not JSON")

	// ErrOperationNotSupportedForObject is returned when operation is not supported for this object.
	ErrOperationNotSupportedForObject = errors.New("operation is not supported for this object in this module")

	// ErrSubscribeEventNotSupportedForObject is returned when subscribe event type is not supported for this object.
	ErrSubscribeEventNotSupportedForObject = errors.New("subscribe event type " +
		"is not supported for this object in this module")

	// ErrObjectNotSupported is returned when operation is not supported for this object.
	ErrObjectNotSupported = errors.New("operation is not supported for this object")

	// ErrResolvingURLPathForObject is returned when URL cannot be implied for object name.
	ErrResolvingURLPathForObject = errors.New("cannot resolve URL path for given object name")

	// ErrFailedToUnmarshalBody is returned when response body cannot be marshalled into some type.
	ErrFailedToUnmarshalBody = errors.New("failed to unmarshal response body")

	// ErrNextPageInvalid is returned when next page token provided in Read operation cannot be understood.
	ErrNextPageInvalid = errors.New("next page token is invalid")

	// ErrInvalidImplementation is returned when implementation assumption is broken.
	// This is not a client issue.
	ErrInvalidImplementation = errors.New("invalid implementation")

	// ErrPayloadNotURLForm is returned when payload is not string key-value pair
	// which could be encoded for POST with content type of application/x-www-form-urlencoded.
	ErrPayloadNotURLForm = errors.New("payload cannot be url-form encoded")

	// ErrResolvingCustomFields is returned when custom fields cannot be retrieved for Read or ListObjectMetadata.
	ErrResolvingCustomFields = errors.New("cannot resolve custom fields")

	ErrGetRecordNotSupportedForObject = errors.New("getRecord is not supported for the object")

	// ErrRecordsOnlyInline is returned by GetRecordsByIds for an object whose records
	// cannot be fetched by id because the provider exposes no singular lookup for it,
	// and whose subscription events instead carry the full record inline in the webhook
	// payload (see SubscriptionEventWithRecord). Slack messages are the motivating case:
	// a message has no standalone id and is retrievable only through the windowed
	// conversations.history/replies calls, while every message event ships the message.
	//
	// It is distinct from ErrGetRecordNotSupportedForObject, which says only that the
	// fetch is unavailable. This error additionally tells the caller where the record
	// does live, so the caller should proceed with no fetched records and read them from
	// the events rather than dropping the batch or retrying the fetch.
	ErrRecordsOnlyInline = errors.New("records for the object are available only inline in the webhook payload")

	// ErrImplementation is returned when the code takes an unexpected or logically invalid execution path.
	// It should be used to explicitly catch cases that would otherwise lead to panics (e.g., nil pointer dereference).
	// This typically indicates a broken assumption or inconsistency in the implementation logic.
	ErrImplementation = errors.New("code took invalid execution path")

	// ErrBadProviderResponse is returned when the provider returns a response that doesn't match the expected format.
	// This can be used when the provider returns a 200 OK status,
	// but the body of the response indicates an error or is missing expected fields.
	ErrBadProviderResponse = errors.New("bad response from provider")

	// ErrProxyNotApplicable indicates that a proxy cannot be used in the given context.
	ErrProxyNotApplicable = errors.New("proxy is not applicable in this context")

	// ErrMissingField indicates that a required field is missing from a response body.
	// This error is returned during response body inspection when attempting to extract
	// important fields that are expected to be present but were not found.
	ErrMissingField = errors.New("missing field")

	// ErrSubscriptionEventList is returned by CollapsedSubscriptionEvent.SubscriptionEventList.
	ErrSubscriptionEventList = errors.New("failed creating []common.SubscriptionEvent")

	// ErrMissingHeader indicates that a required header is missing in HTTP response.
	ErrMissingHeader = errors.New("missing header")

	// ErrPrevSubscriptionResultInvalid is returned when the update subscription expects different shape of data
	// from previous SubscriptionResult. This should not happen and it points to issues with implementation.
	// Likely the result was not created properly by previous Create/Update step.
	ErrPrevSubscriptionResultInvalid = errors.New("previous SubscriptionResult does not match expectations")

	// ErrInvalidVirtualField is returned when Write cannot happen due to invalid virtual field.
	ErrInvalidVirtualField = errors.New("virtual field is invalid")

	// ErrMissingVerificationParams is returned when verification params are nil.
	ErrMissingVerificationParams = errors.New("missing verification params")

	// ErrInvalidVerificationParams is returned when VerificationParams is of unexpected type.
	ErrInvalidVerificationParams = errors.New("invalid verification params")

	// ErrMissingProviderParam is returned when connector expects non-empty value for a param inside VerificationParams.
	ErrMissingProviderParam = errors.New("missing required provider parameter")

	// ErrSearchFilterOperatorUnsupported indicates that the filter operator is not
	// supported by the provider API.
	ErrSearchFilterOperatorUnsupported = errors.New("search filter Operator is not supported by connector")

	// ErrSearchFilterValueUnsupported indicates that the filter value has an
	// unsupported type for the specified search operator.
	ErrSearchFilterValueUnsupported = errors.New("search filter Value is not supported for this operation")
)

// ReadParams defines how we are reading data from a SaaS API.
type ReadParams struct {
	// The name of the object we are reading, e.g. "Account"
	ObjectName string // required

	// The fields we are reading from the object, e.g. ["Id", "Name", "BillingCity"]
	Fields datautils.StringSet // required, at least one field needed

	// NextPage is an opaque token that can be used to get the next page of results.
	NextPage NextPageToken // optional, only set this if you want to read the next page of results

	// Since is an optional timestamp to fetch only records updated **after** this time.
	// Used for incremental reads.
	Since time.Time

	// Until is an optional timestamp to fetch only records updated **up to and including** this time.
	// Pagination stops when records exceed this timestamp.
	Until time.Time

	// Deleted is true if we want to read deleted records instead of active records.
	Deleted bool // optional, defaults to false

	// RawFilter is a filter in the provider's native syntax. Nil means no filter.
	// Connectors that accept one implement connectors.RawFilterConnector, which declares
	// the filter types they support. The type and its meaning depend on the connector:
	//	* Salesforce ("soql"): A SOQL string that comes after the WHERE clause which will be used to filter the records.
	//		Reference: https://developer.salesforce.com/docs/atlas.en-us.soql_sosl.meta/soql_sosl/sforce_api_calls_soql.htm
	//	* Marketo ("activityTypeIds"): Comma-separated activityTypeIds for filtering lead activities.
	//		Note: Only supported when reading Lead Activities (not other endpoints).
	//		Example: "1,6,12" (for visitWebpage, fillOutForm, emailClicked)
	//		Reference: https://developer.adobe.com/marketo-apis/api/mapi/#tag/Activities
	RawFilter *RawFilter // optional

	// BuilderFilter is an optional Ampersand-style structured filter for read actions.
	// Multiple field filters are joined by AND. Only the "eq" operator is supported.
	BuilderFilter *SearchFilter // optional

	// AssociatedObjects specifies a list of related objects to fetch along with the main object.
	// It is optional and supported by the following connectors:
	//	* HubSpot: Supported in Read operation, but not Search.
	//	* Stripe: Only nested objects can be expanded. Specify a dot-separated path
	//		to the property to fetch and expand those objects.
	//		Reference: https://docs.stripe.com/expand#how-it-works
	//	* Capsule: Embeds objects in response.
	//		Reference: https://developer.capsulecrm.com/v2/overview/reading-from-the-api
	AssociatedObjects []string // optional

	// PageSize specifies the # of records to request when making a read request.
	PageSize int // optional

	// Additional options for the read operation that the connector may support.
	// This optional map is used for bespoke connector-specific parameters.
	Opts ReadParamsOpts // optional
}

// Each connector that supports ReadParams.Opts should define its own type and assert it.
// e.g. gong.ReadParamOpts.
type ReadParamsOpts any

func (p ReadParams) IsFirstPage() bool {
	return p.NextPage.String() == ""
}

type WriteHeader struct {
	Key   string
	Value string
}

// WriteParams defines how we are writing data to a SaaS API.
type WriteParams struct {
	// The name of the object we are writing, e.g. "Account"
	ObjectName string // required

	// The external ID of the object instance we are updating. Provided in the case of UPDATE, but not CREATE.
	RecordId string // optional

	// RecordData is a JSON node representing the record of data we want to insert in the case of CREATE
	// or fields of data we want to modify in case of an update
	RecordData any // required

	// Associations contains associations between the object and other objects.
	Associations any // optional

	Headers []WriteHeader // optional
}

// GetRecord converts WriteParams.RecordData into a map-based Record.
//
// If RecordData is already a map[string]any, it is returned directly.
// Otherwise, the value is serialized to JSON and deserialized back into a map.
func (p WriteParams) GetRecord() (Record, error) {
	return RecordDataToMap(p.RecordData)
}

// IsCreate reports whether the Write is creating a new record.
//
// Write is considered a Create when no record identifier is provided.
// Callers should prefer IsCreate over negating IsUpdate for clarity.
func (p WriteParams) IsCreate() bool {
	return p.RecordId == ""
}

// IsUpdate reports whether the write operation is an update rather than a Create.
//
// Write is considered an update when a non-empty RecordId is provided.
// Callers should prefer IsUpdate over negating IsCreate for clarity.
func (p WriteParams) IsUpdate() bool {
	return p.RecordId != ""
}

func (p WriteParams) GetRecordReader() (*bytes.Reader, error) {
	jsonData, err := json.Marshal(p.RecordData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal record data: %w", err)
	}

	return bytes.NewReader(jsonData), nil
}

// RecordDataToMap converts WriteParams.RecordData into a map[string]any.
//
// When possible use WriteParams.GetRecord instead.
//
// If RecordData is already a map, it is returned directly.
// Otherwise, it is serialized to JSON and then deserialized back into a map.
func RecordDataToMap(recordData any) (map[string]any, error) {
	if object, ok := recordData.(map[string]any); ok {
		return object, nil
	}

	bytes, err := json.Marshal(recordData)
	if err != nil {
		return nil, err
	}

	object := make(map[string]any)
	if err = json.Unmarshal(bytes, &object); err != nil {
		return nil, err
	}

	return object, nil
}

// RecordDataToStruct converts params.RecordData (any) into the concrete generic type S.
//
// The conversion is performed by JSON round-trip: the function marshals
// params.RecordData to JSON and then unmarshals that JSON into the result value of type S.
//
// Returns the zero value of S and a non-nil error if marshaling or unmarshaling fails.
func RecordDataToStruct[S any](params WriteParams) (payload S, err error) {
	var data []byte

	data, err = json.Marshal(params.RecordData)
	if err != nil {
		return payload, err
	}

	if err = json.Unmarshal(data, &payload); err != nil {
		return payload, err
	}

	return payload, nil
}

// DeleteParams defines how we are deleting data in SaaS API.
type DeleteParams struct {
	// The name of the object we are deleting, e.g. "Account"
	ObjectName string // required

	// The external ID of the object instance we are removing.
	RecordId string // required

	// Headers contains additional headers to be added to the delete request.
	Headers []WriteHeader // optional
}

// NextPageToken is an opaque token that can be used to get the next page of results.
// Callers are encouraged to treat this as an opaque string, and not attempt to parse it.
// And although each provider will be different, callers should expect that this token
// will expire after some period of time. So long-term storage of this token is not recommended.
type NextPageToken string

func (t NextPageToken) String() string {
	return string(t)
}

// ReadResult is what's returned from reading data via the Read call.
type ReadResult struct {
	// Rows is the number of total rows in the result.
	Rows int64 `json:"rows"`
	// Data is an array where each element represents a ReadResultRow.
	Data []ReadResultRow `json:"data"`
	// NextPage is an opaque token that can be used to get the next page of results.
	NextPage NextPageToken `json:"nextPage,omitempty"`
	// Done is true if there are no more pages to read.
	Done bool `json:"done,omitempty"`
}

// ReadResultRow is a single row of data returned from a Read call, which contains
// the requested fields, as well as the raw JSON response from the provider.
type ReadResultRow struct {
	// Fields is a map of requested provider field names to values.
	// All field names are in lowercase (eg: accountid, name, billingcityid)
	Fields map[string]any `json:"fields"`
	// Associations is a map of associated objects to the main object.
	// The key is the associated object name, and the value is an array of associated object ids.
	Associations map[string][]Association `json:"associations,omitempty"`
	// Raw is the raw JSON response from the provider.
	Raw map[string]any `json:"raw"`
	// RecordId is the ID of the record.
	Id string `json:"id,omitempty"`
}

// Association is a struct that represents an association between two objects.
// If you think of an association as a directed edge between two nodes, then
// the ObjectID is the target node. The source node is represented by ReadResultRow.
type Association struct {
	// ObjectID is the ID of the associated object.
	ObjectId string         `json:"objectId"`
	Raw      map[string]any `json:"raw,omitempty"`
	// ProviderAssociationMetadata holds provider-specific metadata about the association type.
	// For HubSpot, this includes category, typeId, and label from the associations API.
	ProviderAssociationMetadata map[string]any `json:"providerAssociationMetadata,omitempty"`
}

// WriteResult represents the outcome of a single record write operation.
type WriteResult struct {
	// Success is true if write succeeded.
	Success bool `json:"success"`
	// RecordId is the ID of the written record.
	RecordId string `json:"recordId,omitempty"` // optional
	// Errors is list of error record returned by the API.
	Errors []any `json:"errors,omitempty"` // optional
	// Data is a JSON node containing data about the properties that were updated.
	Data map[string]any `json:"data,omitempty"` // optional
}

// DeleteResult represents the outcome of a single record delete operation.
type DeleteResult struct {
	// Success is true if deletion succeeded.
	Success bool `json:"success"`
}

// BatchStatus describes the aggregate outcome of a batch operation.
type BatchStatus string

const (
	BatchStatusSuccess BatchStatus = "success"
	BatchStatusFailure BatchStatus = "failure"
	BatchStatusPartial BatchStatus = "partial"
)

// WriteType specifies the type of write operation (create, update, delete, upsert).
type WriteType string

const (
	WriteTypeCreate WriteType = "create"
	WriteTypeUpdate WriteType = "update"
	WriteTypeDelete WriteType = "delete"
	WriteTypeUpsert WriteType = "upsert"
)

// BatchPolicy configures the behavior of batch write operations.
// This struct is extensible for future batch configuration options.
type BatchPolicy struct {
	// AllOrNone controls whether partial success is allowed.
	// When true, if any record fails, the entire batch is rolled back.
	// When false (default), successful records are committed even if others fail.
	// If nil, defaults to false (partial success allowed).
	AllOrNone *bool `json:"allOrNone,omitempty"`
}

// GetAllOrNone returns the AllOrNone value, defaulting to false if nil.
func (p *BatchPolicy) GetAllOrNone() bool {
	if p == nil || p.AllOrNone == nil {
		return false
	}

	return *p.AllOrNone
}

// BatchWriteParam defines the input required to execute a batch write operation.
// It allows creating, updating, or upserting multiple records in a single request.
type BatchWriteParam struct {
	// ObjectName identifies the target object for the write operation.
	ObjectName ObjectName
	// Type defines how the records should be processed: create, update, or upsert.
	Type WriteType
	// Batch contains the collection of record payloads to be written.
	Batch BatchItems
	// Headers contains additional headers to be added to the request.
	Headers []WriteHeader // optional
	// Policy configures batch write behavior (partial success, etc.)
	Policy *BatchPolicy
	// Deprecated: Use Policy.AllOrNone instead.
	AllOrNone *bool
}

// GetAllOrNone returns the effective AllOrNone value.
// Prefers Policy.AllOrNone if set, falls back to deprecated AllOrNone field,
// defaults to false (partial success allowed) if neither is set.
func (p BatchWriteParam) GetAllOrNone() bool {
	if p.Policy != nil && p.Policy.AllOrNone != nil {
		return *p.Policy.AllOrNone
	}

	if p.AllOrNone != nil {
		return *p.AllOrNone
	}

	return false // default: partial success allowed
}

func TransformWriteHeaders(headers []WriteHeader, mode HeaderMode) []Header {
	transformedHeaders := make([]Header, 0, len(headers))
	for _, header := range headers {
		transformedHeaders = append(transformedHeaders, Header{
			Key:   header.Key,
			Value: header.Value,
			Mode:  mode,
		})
	}

	return transformedHeaders
}

type BatchItem struct {
	Record       map[string]any
	Associations any
}

func (i BatchItem) GetRecord() (Record, error) {
	return RecordDataToMap(i.Record)
}

type BatchItems []BatchItem

func (p BatchWriteParam) IsCreate() bool {
	return p.Type == WriteTypeCreate
}

func (p BatchWriteParam) IsUpdate() bool {
	return p.Type == WriteTypeUpdate
}

type Record map[string]any

func (p BatchWriteParam) GetRecords() ([]Record, error) {
	return datautils.ForEachWithErr(p.Batch, func(batchItem BatchItem) (Record, error) {
		return RecordDataToMap(batchItem.Record)
	})
}

// BatchWriteResult represents the outcome of a provider batch write operation.
//
// It contains both a high-level summary of the batch and detailed per-record results.
//
// Providers may return more errors than there are payload items, or omit identifiers
// that would allow matching errors to specific records. In such cases, unmatched or
// batch-level issues are collected in the top-level Errors slice.
//
// Each identifiable record—matched by reference ID or record ID—produces a WriteResult
// entry in Results. If multiple identifiable errors occurred for the same record, they
// are grouped under WriteResult.Errors.
//
// Top-level Errors represent issues that apply to the batch as a whole or to records
// that could not be reliably matched to payload items.
type BatchWriteResult struct {
	// Status summarizes the batch outcome (success, failure, or partial).
	Status BatchStatus
	// Errors lists top-level errors that are not tied to specific records.
	// While errors that are specific to certain records are found in Results[i].Errors
	Errors []any
	// Results contains the detailed outcomes for each record in the batch.
	Results []WriteResult
	// SuccessCount is the number of successfully written records.
	SuccessCount int `json:"successCount"`
	// FailureCount is the number of failed records.
	FailureCount int `json:"failureCount"`
}

// WriteMethod is signature for any HTTP method that performs write modifications.
// Ex: Post/Put/Patch.
type WriteMethod func(context.Context, string, any, ...Header) (*JSONHTTPResponse, error)

// NewHTTPError creates a new error with the given HTTP status.
func NewHTTPError(status int, body []byte, headers Headers, err error) error {
	if status < 1 || status > 599 {
		return err
	}

	// Just in case the caller mutates the body after passing it in,
	// we make a copy of the body to ensure that the error contains
	// the original body.
	var bodyCopy []byte

	if body != nil {
		bodyCopy = make([]byte, len(body))
		copy(bodyCopy, body)
	}

	return &HTTPError{
		Status:  status,
		Headers: headers,
		Body:    bodyCopy,
		err:     err,
	}
}

// HTTPError is an error that contains both an error and details
// about the HTTP response that caused the error. It includes
// the HTTP status code, headers, and body of the response.
// Body and Headers are optional and may be nil if not available.
type HTTPError struct {
	// Status is the original HTTP status.
	Status int

	// Headers are the HTTP headers of the response, if available.
	Headers Headers // optional

	// Body is the raw response body, if available.
	Body []byte // optional

	// The underlying error
	err error
}

func (r HTTPError) Error() string {
	if r.Status > 0 {
		return fmt.Sprintf("HTTP status %d: %v", r.Status, r.err)
	}

	return r.err.Error()
}

func (r HTTPError) Unwrap() error {
	return r.err
}

// ErrorClass derives a stable class for this HTTP error. The status code is
// the primary signal (e.g. 401 → auth_invalidated, 477 → provider_migration,
// 5xx → provider_5xx); if the status doesn't map cleanly, we defer to the
// wrapped error, which self-classifies via the Classifier interface.
func (r HTTPError) ErrorClass() ErrorClass {
	if class, ok := classOfHTTPStatus(r.Status); ok {
		return class
	}

	if r.err == nil {
		return ErrorClassUnknown
	}

	var c Classifier
	if errors.As(r.err, &c) {
		return c.ErrorClass()
	}

	return ErrorClassUnknown
}

type ListObjectMetadataResult struct {
	// Result is a map of object names to object metadata
	Result map[string]ObjectMetadata

	// Errors is a map of object names to errors
	Errors map[string]error
}

// RecordCountParams contains parameters for getting record counts.
type RecordCountParams struct {
	// ObjectName is the name of the object to count records for.
	ObjectName string

	// SinceTimestamp is an optional timestamp to count only records updated after this time.
	SinceTimestamp *time.Time

	// UntilTimestamp is an optional timestamp to count only records updated up to this time.
	UntilTimestamp *time.Time
}

// RecordCountResult contains the result of a record count operation.
type RecordCountResult struct {
	// Count is the number of records matching the query.
	Count int
}

func NewListObjectMetadataResult() *ListObjectMetadataResult {
	return &ListObjectMetadataResult{
		Result: make(map[string]ObjectMetadata),
		Errors: make(map[string]error),
	}
}

func (r ListObjectMetadataResult) GetObjectMetadata(objectName string) *ObjectMetadata {
	object, ok := r.Result[objectName]
	if !ok {
		return nil
	}

	if object.Fields != nil {
		return NewObjectMetadata(object.DisplayName, object.Fields)
	}

	// Metadata uses old format and stores data at FieldsMap.
	object.Fields = make(FieldsMetadata)
	if object.FieldsMap == nil {
		object.FieldsMap = make(map[string]string)
	}

	return &object
}

// AppendError will associate an error with the object.
// It is possible that single object may have multiple errors.
func (r ListObjectMetadataResult) AppendError(objectName string, err error) {
	r.Errors[objectName] = errors.Join(r.Errors[objectName], err)
}

type ObjectMetadata struct {
	// Provider's display name for the object.
	DisplayName string

	// Fields is a map of field names to FieldMetadata.
	// Some legacy connectors do not populate this, but only populates FieldsMap.
	Fields FieldsMetadata

	// Deprecated: for new connectors, please only populate and read `ObjectMetadata.Fields`.
	// FieldsMap is a map of field names to field display names.
	// TODO: Remove this field once all connectors populate Fields.
	FieldsMap map[string]string
}

// NewObjectMetadata constructs ObjectMetadata.
// This will automatically infer fields map from field metadata map. This construct exists for such convenience.
func NewObjectMetadata(displayName string, fields FieldsMetadata) *ObjectMetadata {
	return &ObjectMetadata{
		DisplayName: displayName,
		Fields:      fields,
		FieldsMap:   inferDeprecatedFieldsMap(fields),
	}
}

// AddFieldMetadata updates Fields and FieldsMap fields ensuring data consistency.
func (m *ObjectMetadata) AddFieldMetadata(fieldName string, fieldMetadata FieldMetadata) {
	m.Fields[fieldName] = fieldMetadata
	m.FieldsMap[fieldName] = fieldMetadata.DisplayName
}

func (m *ObjectMetadata) RemoveFieldMetadata(fieldName string) {
	delete(m.Fields, fieldName)
	delete(m.FieldsMap, fieldName)
}

type FieldMetadata struct {
	// DisplayName is a human-readable field name.
	DisplayName string

	// ValueType is a set of Ampersand defined field types.
	ValueType ValueType

	// ProviderType is the raw type, a term used by provider API.
	// Each is mapped to an Ampersand ValueType.
	ProviderType string

	// ReadOnly would indicate if field can be modified or only read.
	//
	// This is the collapsed view: it cannot express a field that can be set on create but
	// not changed afterwards, which is a shape every major CRM has. Permissions carries
	// the distinction. ReadOnly is kept, and kept populated, because callers depend on it.
	ReadOnly *bool

	// Permissions describes what the connected credential can actually do with this
	// field, as reported by the provider.
	//
	// Nil when the provider does not report it. A nil member within it means the same
	// thing for that one operation -- deliberately distinct from false, which is a
	// positive "no".
	Permissions *FieldPermissions

	// IsCustom indicates whether the field is user-defined or custom.
	// True means the field was added by the user, false means it is native to the provider.
	IsCustom *bool

	// IsRequired indicates whether a value for the field is mandatory
	// when creating or updating the object.
	// True means the field must have a value, false means it is optional.
	IsRequired *bool

	// FieldId is the provider's unique identifier for this field.
	// It is nil when the provider does not expose field identifiers.
	FieldId *string //nolint:revive

	// Values is a list of possible values for this field.
	// It is applicable only if the type is either singleSelect or multiSelect, otherwise slice is nil.
	Values []FieldValue

	// ReferenceTo is the list of object types this field references.
	// It is applicable only if the ProviderType is "reference" (i.e. a lookup field), otherwise nil.
	ReferenceTo []string
}

// FieldPermissions describes what can be done with a field, separating the three
// operations that ReadOnly collapses into one.
//
// The distinction is the onboarding question. "Can this customer write this field" has a
// different answer for a field that is set once at creation (Createable, not Updateable)
// than for one that is genuinely immutable, and both collapse to ReadOnly=false today --
// as does a field that can be updated but not set on create. Salesforce and Dynamics both
// report the two separately and we were discarding it.
//
// Each member is nil when the provider does not report that operation, which is a
// different statement from false.
type FieldPermissions struct {
	// Readable indicates the field can be read.
	Readable *bool

	// Createable indicates the field can be set when creating a record.
	Createable *bool

	// Updateable indicates the field can be changed on an existing record.
	Updateable *bool
}

// IsWritable reports whether the field can be written in either direction. It is the
// closest equivalent to !ReadOnly, and returns false when nothing is known.
func (p *FieldPermissions) IsWritable() bool {
	if p == nil {
		return false
	}

	return (p.Createable != nil && *p.Createable) || (p.Updateable != nil && *p.Updateable)
}

type FieldsMetadata map[string]FieldMetadata

func (f FieldsMetadata) AddFieldWithDisplayOnly(fieldName string, displayName string) {
	f[fieldName] = FieldMetadata{
		DisplayName:  displayName,
		ValueType:    "",
		ProviderType: "",
		Values:       nil,
	}
}

type FieldValue struct {
	Value        string
	DisplayValue string
}

type FieldValues []FieldValue

type PostAuthInfo struct {
	CatalogVars          *map[string]string
	RawResponse          *JSONHTTPResponse
	ProviderWorkspaceRef string
}

type SubscriptionEventType string

const (
	SubscriptionEventTypeCreate            SubscriptionEventType = "create"
	SubscriptionEventTypeUpdate            SubscriptionEventType = "update"
	SubscriptionEventTypeDelete            SubscriptionEventType = "delete"
	SubscriptionEventTypeAssociationUpdate SubscriptionEventType = "associationUpdate"
	SubscriptionEventTypeOther             SubscriptionEventType = "other"
)

type SubscriptionEventPreLoadData struct {
	RequestHeaders *http.Header
}

// Event represents a raw webhook payload and serves as the common abstraction across all event types in the system.
// Implementations are expected to provide access to the underlying payload in a normalized map form.
//
// The following higher-level event interfaces build on top of Event
// and should be considered during implementation:
//   - SubscriptionEvent: core interface for all subscription-related events
//   - SubscriptionUpdateEvent: specialization for update/change events
//   - CollapsedSubscriptionEvent: for payloads containing multiple events
//
// A concrete provider event type may implement one or more of these
// interfaces depending on the structure of the incoming webhook payload.
type Event interface {
	RawMap() (map[string]any, error)
}

// SubscriptionEvent is an interface for webhook events coming from the provider.
// This interface defines methods to extract information from the webhook event.
type SubscriptionEvent interface {
	Event

	EventType() (SubscriptionEventType, error)
	RawEventName() (string, error)
	ObjectName() (string, error)
	Workspace() (string, error)
	RecordId() (string, error)
	EventTimeStampNano() (int64, error)

	// PreLoadData is used to preload data into the subscription event.
	// Assume that the data will include the entire request body in case it is needed for the event processing.
	// This method will be called for every event as the first step in the event processing.
	PreLoadData(data *SubscriptionEventPreLoadData) error
}

type SubscriptionUpdateEvent interface {
	SubscriptionEvent

	// UpdatedFields returns the fields that were updated in the event.
	UpdatedFields() ([]string, error)
}

// SubscriptionEventWithRecord is implemented by events that carry a record inline.
// The inline record may be incomplete, so callers may still prefer a provider fetch.
type SubscriptionEventWithRecord interface {
	SubscriptionEvent

	// Record returns the single record carried inline in the webhook payload as a
	// ReadResultRow, marshaled the same way a read returns it: Raw holds the full
	// provider record and Fields holds the requested subset (lowercased), selected
	// from the given fields. This lets callers map the inline record exactly like a
	// fetched read, without a GetRecordsByIds call.
	Record(fields []string) (ReadResultRow, error)
}

// SubscriptionEventWithCompleteRecord is implemented when the inline record is
// authoritative and callers can skip the provider fetch.
type SubscriptionEventWithCompleteRecord interface {
	SubscriptionEventWithRecord

	// InlineRecordIsComplete reports whether Record returns everything a fetch would, letting the
	// caller skip GetRecordsByIds.
	InlineRecordIsComplete() bool
}

// CollapsedSubscriptionEvent some providers send multiple events in a single webhook payload.
// This interface is used to extract individual events to SubscriptionEvent type
// from a collapsed event for webhook parsing and processing.
type CollapsedSubscriptionEvent interface {
	Event

	// SubscriptionEventList collapses the event response into the list of messages.
	// In case of an error returns ErrSubscriptionEventList.
	SubscriptionEventList() ([]SubscriptionEvent, error)
}

// WebhookRequest is a struct that contains the request parameters for a webhook.
type WebhookRequest struct {
	Headers http.Header
	Body    []byte
	URL     string
	Method  string
}

// VerificationParams is a struct that contains the parameters specific to the provider.
type VerificationParams struct {
	Param any
}

func inferDeprecatedFieldsMap(fields FieldsMetadata) map[string]string {
	fieldsMap := make(map[string]string)

	for name, field := range fields {
		fieldsMap[name] = field.DisplayName
	}

	return fieldsMap
}

type RegistrationResult struct {
	RegistrationRef string
	Result          any // struct depends on the provider
	Status          RegistrationStatus
}

type RegistrationStatus string

const (
	// RegistrationStatusPending registration is pending and not yet complete.
	RegistrationStatusPending RegistrationStatus = "pending"
	// RegistrationStatusFailed registration returned error, and all intermittent steps are rolled back.
	RegistrationStatusFailed RegistrationStatus = "failed"
	// RegistrationStatusSuccess successful registration.
	RegistrationStatusSuccess RegistrationStatus = "success"
	// RegistrationStatusFailedToRollback registration returned error, and failed to rollback some intermittent steps.
	RegistrationStatusFailedToRollback RegistrationStatus = "failed_to_rollback"
)

type SubscriptionRegistrationParams struct {
	Request any `json:"request" validate:"required"`
}

type ObjectEvents struct {
	// ["create", "update", "delete"] our regular CRUD operation events
	// we translate to provider-specific names contact.creation
	Events SubscriptionEventTypes
	// ["email", "fax"] fields to watch for an update subscription
	WatchFields []string
	// true if all fields should be watched for an update subscription
	// this is provider specific, and not all providers support this.
	WatchFieldsAll bool
	// any non CRUD operations with provider specific event names
	// eg)  ["contact.merged"] for hubspot or ["jira_issue:restored", "jira_issue:archived"] for jira.
	PassThroughEvents []string
}

// SubscriptionEventTypes is a list of subscription event types representing the operations to subscribe to.
type SubscriptionEventTypes []SubscriptionEventType

// Equals checks if two SubscriptionEventTypes lists contain the same event types.
// The comparison is order-independent.
func (t SubscriptionEventTypes) Equals(otherTypes SubscriptionEventTypes) bool {
	if len(t) != len(otherTypes) {
		return false
	}

	first := datautils.NewSetFromList(t)
	second := datautils.NewSetFromList(otherTypes)

	return first.Equals(second)
}

// Equals checks if two ObjectEvents configurations are identical.
// All fields must match: WatchFieldsAll, Events, WatchFields, and PassThroughEvents.
func (o ObjectEvents) Equals(other ObjectEvents) bool {
	if o.WatchFieldsAll != other.WatchFieldsAll {
		return false
	}

	if !o.Events.Equals(other.Events) {
		return false
	}

	if !datautils.NewSetFromList(o.WatchFields).Equals(datautils.NewSetFromList(other.WatchFields)) {
		return false
	}

	if !datautils.NewSetFromList(o.PassThroughEvents).Equals(datautils.NewSetFromList(other.PassThroughEvents)) {
		return false
	}

	return true
}

type ObjectName string

func (n ObjectName) String() string {
	return string(n)
}

type SubscribeParams struct {
	// Request contains provider-specific parameters that are unique to each subscription.
	// These parameters can be either optional or required depending on the provider's API requirements.
	// Each provider defines its own request structure (e.g., webhook URL, secret, unique reference, etc.)
	// that must be provided when creating subscriptions. The structure is provider-specific and should
	// match the provider's expected request format for subscription operations.
	Request any
	// RegistrationResult is the result of the Connector.Register call.
	// Connector.Subscribe requires information from the registration.
	// Not all providers require registration, so this is optional.
	// eg) Salesforce and HubSpot require registration because
	RegistrationResult *RegistrationResult
	// SubscriptionEvents is a normalized view representing the exact subscription state
	// that should be maintained in the provider's system. This field specifies which
	// objects and events the caller wants to subscribe to, using a provider-agnostic
	// format. Connector.Subscribe method will translate these normalized events to its own event
	// naming conventions when creating subscriptions. This represents the desired
	// state, which may differ from the actual state returned in SubscriptionResult.ObjectEvents
	// if some subscription operations fail or are rolled back.
	SubscriptionEvents map[ObjectName]ObjectEvents
}

type SubscriptionResult struct { // this corresponds to each API call.
	// Result contains the provider's original response data in its raw form.
	// This field preserves the complete, unmodified response from the provider's API,
	// allowing callers to access all original metadata, IDs, timestamps, and other
	// provider-specific information that may not be represented in the transformed ObjectEvents.
	// The structure of Result is provider-specific and should match the provider's actual API response format.
	Result any
	// ObjectEvents represents the transformed view of the subscription state after the operation.
	// This field contains a normalized, provider-agnostic representation of which objects and events
	// are currently subscribed in the provider's system. It reflects the exact state after
	// creating, updating, or deleting subscriptions, and may differ from the requested subscriptions
	// if some operations failed or were rolled back. This transformed view is useful for tracking
	// the actual subscription state without needing to parse provider-specific response formats.
	ObjectEvents map[ObjectName]ObjectEvents
	Status       SubscriptionStatus

	// Below fields are soon to be DEPRECATED, and will be removed in a future release.
	// Use ObjectEvents instead.
	Objects []ObjectName
	Events  []SubscriptionEventType
	// ["create", "update", "delete"]
	// our regular CRUD operation events we translate to provider-specific names contact.creation
	UpdateFields []string
	// ["email", "fax"]
	PassThroughEvents []string
	// provider specific events ["contact.merged"] for hubspot or ["jira_issue:restored", "jira_issue:archived"] for jira.
}

// NewEmptyObjectEvents creates the subscription state where each object is not subscribed to any events.
func NewEmptyObjectEvents(names []ObjectName) map[ObjectName]ObjectEvents {
	events := make(map[ObjectName]ObjectEvents)
	for _, objectName := range names {
		events[objectName] = ObjectEvents{}
	}

	return events
}

func (r SubscriptionResult) ObjectNames() []ObjectName {
	return datautils.FromMap(r.ObjectEvents).Keys()
}

type SubscriptionStatus string

const (
	// SubscriptionStatusPending registration is pending and not yet complete.
	SubscriptionStatusPending SubscriptionStatus = "pending"
	// SubscriptionStatusFailed registration returned error, and all intermittent steps are rolled back.
	SubscriptionStatusFailed SubscriptionStatus = "failed"
	// SubscriptionStatusSuccess successful registration.
	SubscriptionStatusSuccess SubscriptionStatus = "success"
	// SubscriptionStatusFailedToRollback registration returned error, and failed to rollback some intermittent steps.
	SubscriptionStatusFailedToRollback SubscriptionStatus = "failed_to_rollback"
)

// Resolve combines multiple subscription statuses and returns the most severe status.
// The priority order (from worst to best) is:
//  1. failed_to_rollback (worst - error occurred AND cleanup failed)
//  2. failed (error occurred but cleanup succeeded)
//  3. pending (registration in progress)
//  4. success (best - registration completed successfully)
//
// If any status in the input is failed_to_rollback, the result is failed_to_rollback.
// If any status is failed (and no failed_to_rollback), the result is failed.
// If all statuses are pending, the result is pending.
// Only if all statuses are success, the result is success.
//
// Parameters:
//   - others: One or more additional subscription statuses to merge with the current status
//
// Returns:
//   - The most severe status among all inputs
//
// Example:
//
//	status := SubscriptionStatusSuccess
//	status.Merge(SubscriptionStatusSuccess, SubscriptionStatusFailed) // returns SubscriptionStatusFailed
func (s SubscriptionStatus) Resolve(others ...SubscriptionStatus) SubscriptionStatus {
	if len(others) == 0 {
		return s
	}

	// Define priority: lower number = higher priority (more severe)
	priority := map[SubscriptionStatus]int{
		SubscriptionStatusFailedToRollback: 1,
		SubscriptionStatusFailed:           2, // nolint:mnd
		SubscriptionStatusPending:          3, // nolint:mnd
		SubscriptionStatusSuccess:          4, // nolint:mnd
	}

	// Start with the current status's priority
	minPriority := priority[s]

	// Find the most severe status (lowest priority number)
	for _, other := range others {
		if otherPriority := priority[other]; otherPriority < minPriority {
			minPriority = otherPriority
		}
	}

	// Return the status with the lowest priority number
	for status, prio := range priority {
		if prio == minPriority {
			return status
		}
	}

	// Fallback (should never reach here if all statuses are valid)
	return s
}

type SearchFilter struct {
	// multiple filters are joined by `and` by default.
	FieldFilters []FieldFilter `json:"fieldFilters" validate:"required,dive"`
}

type FieldFilter struct {
	FieldName string         `json:"fieldName" validate:"required"`
	Operator  FilterOperator `json:"operator"  validate:"required"`
	Value     any            `json:"value"     validate:"required"`
}

type FilterOperator string

const (
	// FilterOperatorEQ represents the equality operator.
	// Example: userName eq "John".
	FilterOperatorEQ FilterOperator = "eq"

	// FilterOperatorIn represents the set membership operator.
	// Example: orderId in (2,3,4).
	FilterOperatorIn FilterOperator = "in"
)

type SearchParams struct {
	ObjectName string `json:"objectName" validate:"required"`

	// Fields to return in the search result.
	Fields   datautils.StringSet `json:"fields"             validate:"required"`
	Filter   SearchFilter        `json:"filter"             validate:"required"`
	NextPage NextPageToken       `json:"nextPage,omitempty"`

	// RawFilter is a filter in the provider's native syntax, as for ReadParams.RawFilter.
	// A search needs exactly one of Filter or RawFilter.
	RawFilter *RawFilter `json:"rawFilter,omitempty"`

	// Page Limit for the search. If omitted, return provider's default limit.
	Limit int64 `json:"limit,omitempty"`

	// AssociatedObjects specifies a list of related objects to fetch along with the main object.
	// Optional.
	AssociatedObjects []string `json:"associatedObjects,omitempty"`
}

type SearchResult = ReadResult
