package dynamicscrm

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/interpreter"
)

func TestErrorClassification(t *testing.T) { // nolint:funlen
	t.Parallel()

	tests := []struct {
		name        string
		statusCode  int
		body        string
		expectedErr error
		notErr      error
		contains    []string
		notContains []string
	}{
		{
			name:       "Dataverse 500 sent with HTTP 400 is a server error",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80040216",
				"message":"An unexpected error occurred.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionCategory":"SystemFailure",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionMessageName":"DBConnectionOrTransactionInitializationFailed",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":"500",
				"@Microsoft.PowerApps.CDS.InnerError.Message":"An unexpected error occurred."
			}}`,
			expectedErr: common.ErrServer,
			notErr:      common.ErrBadRequest,
			contains: []string{
				"An unexpected error occurred. | code 0x80040216 | DBConnectionOrTransactionInitializationFailed",
			},
			// Inner message equals the message, so it is not repeated.
			notContains: []string{"DBConnectionOrTransactionInitializationFailed | An unexpected error occurred."},
		},
		{
			name:       "Dataverse 400 sent with HTTP 400 is a bad request",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80060888",
				"message":"Could not find a property named 'x' on type 'Microsoft.Dynamics.CRM.account'.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":"400"
			}}`,
			expectedErr: common.ErrBadRequest,
			notErr:      common.ErrServer,
			contains:    []string{"Could not find a property named 'x'", "code 0x80060888"},
		},
		{
			name:       "Missing Dataverse status keeps the HTTP status classification",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80060888",
				"message":"Could not find a property named 'x' on type 'Microsoft.Dynamics.CRM.account'."
			}}`,
			expectedErr: common.ErrBadRequest,
			notErr:      common.ErrServer,
			contains:    []string{"Could not find a property named 'x'", "code 0x80060888"},
		},
		{
			name:       "Non-numeric Dataverse status keeps the HTTP status classification",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80040216",
				"message":"An unexpected error occurred.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":"abc"
			}}`,
			expectedErr: common.ErrBadRequest,
			notErr:      common.ErrServer,
		},
		{
			name:       "Empty Dataverse status keeps the HTTP status classification",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80040216",
				"message":"An unexpected error occurred.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":""
			}}`,
			expectedErr: common.ErrBadRequest,
			notErr:      common.ErrServer,
		},
		{
			name:       "Dataverse status outside the default mapping keeps the HTTP status classification",
			statusCode: http.StatusBadRequest,
			body: `{"error":{
				"code":"0x80040237",
				"message":"A record with matching key values already exists.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":"409"
			}}`,
			expectedErr: common.ErrBadRequest,
			notErr:      interpreter.ErrEmptyResponse,
		},
		{
			name:       "Inner message different from the message is included",
			statusCode: http.StatusInternalServerError,
			body: `{"error":{
				"code":"0x80040216",
				"message":"An unexpected error occurred.",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionMessageName":"GenericSqlError",
				"@Microsoft.PowerApps.CDS.ErrorDetails.ApiExceptionHttpStatusCode":"500",
				"@Microsoft.PowerApps.CDS.InnerError.Message":"Sql error: Timeout expired."
			}}`,
			expectedErr: common.ErrServer,
			notErr:      common.ErrBadRequest,
			contains: []string{
				"An unexpected error occurred. | code 0x80040216 | GenericSqlError | Sql error: Timeout expired.",
			},
		},
	}

	responder := interpreter.NewFaultyResponder(errorFormats, nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := responder.HandleErrorResponse(&http.Response{StatusCode: tt.statusCode}, []byte(tt.body))

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}

			if tt.notErr != nil && errors.Is(err, tt.notErr) {
				t.Fatalf("expected error not to be %v, got %v", tt.notErr, err)
			}

			for _, text := range tt.contains {
				if !strings.Contains(err.Error(), text) {
					t.Errorf("expected error text to contain %q, got %q", text, err.Error())
				}
			}

			for _, text := range tt.notContains {
				if strings.Contains(err.Error(), text) {
					t.Errorf("expected error text not to contain %q, got %q", text, err.Error())
				}
			}
		})
	}
}
