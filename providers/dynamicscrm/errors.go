package dynamicscrm

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/amp-labs/connectors/common/interpreter"
)

var errorFormats = interpreter.NewFormatSwitch( // nolint:gochecknoglobals
	[]interpreter.FormatTemplate{
		{
			MustKeys: nil,
			Template: func() interpreter.ErrorDescriptor { return &CRMResponseError{} },
		},
	}...,
)

type CRMResponseError struct {
	Err CRMError `json:"error"`
}

type CRMError struct {
	*EnhancedCRMError

	Code    string `json:"code"`
	Message string `json:"message"`
}

// EnhancedCRMError holds the Dataverse annotations that may accompany an error.
// https://learn.microsoft.com/en-us/power-apps/developer/data-platform/webapi/compose-http-requests-handle-errors
type EnhancedCRMError struct {
	HelpLink     string `json:"@Microsoft.PowerApps.CDS.HelpLink"`           // nolint:tagliatelle
	TraceText    string `json:"@Microsoft.PowerApps.CDS.TraceText"`          // nolint:tagliatelle
	InnerMessage string `json:"@Microsoft.PowerApps.CDS.InnerError.Message"` // nolint:tagliatelle
	// Name of the Dataverse exception, e.g. "DBConnectionOrTransactionInitializationFailed".
	ExceptionMessageName string `json:"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionMessageName"` // nolint:tagliatelle,lll
	// HTTP status Dataverse assigns to the exception, as a string, e.g. "500".
	// It can differ from the HTTP status of the response.
	ExceptionHTTPStatusCode string `json:"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode"` // nolint:tagliatelle,lll
}

// CombineErr classifies the error by the Dataverse exception status when the body has one,
// because Dataverse can return internal failures with HTTP 400. Without a usable exception
// status, the error stays classified by the HTTP status of the response.
func (r CRMResponseError) CombineErr(base error) error {
	base = r.Err.exceptionStatusErr(base)

	details := r.Err.details()
	if len(details) == 0 {
		return base
	}

	return fmt.Errorf("%w: %s", base, details)
}

// exceptionStatusErr returns the error for the Dataverse exception status, or base when the status
// is missing, not a number, or one the default status mapping has no specific error for.
func (e CRMError) exceptionStatusErr(base error) error {
	if e.EnhancedCRMError == nil {
		return base
	}

	statusCode, err := strconv.Atoi(strings.TrimSpace(e.ExceptionHTTPStatusCode))
	if err != nil || statusCode < http.StatusBadRequest || statusCode > 599 { // nolint:mnd
		return base
	}

	// Without a body, statuses outside the default mapping come back as ErrEmptyResponse,
	// which would hide the classification already made from the HTTP status.
	mapped := interpreter.DefaultStatusCodeMappingToErr(&http.Response{StatusCode: statusCode}, nil)
	if errors.Is(mapped, interpreter.ErrEmptyResponse) {
		return base
	}

	return mapped
}

// details is the error text: message, then the Dataverse code, exception name,
// and inner message when it adds something.
func (e CRMError) details() string {
	parts := make([]string, 0, 4) // nolint:mnd

	if len(e.Message) > 0 {
		parts = append(parts, e.Message)
	}

	if len(e.Code) > 0 {
		parts = append(parts, "code "+e.Code)
	}

	if e.EnhancedCRMError != nil {
		if len(e.ExceptionMessageName) > 0 {
			parts = append(parts, e.ExceptionMessageName)
		}

		if len(e.InnerMessage) > 0 && e.InnerMessage != e.Message {
			parts = append(parts, e.InnerMessage)
		}
	}

	return strings.Join(parts, " | ")
}
