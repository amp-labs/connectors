package reader

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/amp-labs/connectors/common"
)

// afterIDPageTokenPrefix starts a NextPage token that resumes a capped read after a record Id.
// Salesforce's own next page tokens are URL paths, so they never start with it.
const afterIDPageTokenPrefix = "after-id:"

// salesforceIDPattern matches a 15 or 18 character Salesforce record Id.
var salesforceIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]{15}(?:[a-zA-Z0-9]{3})?$`)

// NextPageToken represents the two pagination mechanisms supported by connector reads.
//
// Salesforce normally provides a nextRecordsUrl in the response, which is
// used directly to retrieve the next batch.
// However, queries with a SOQL LIMIT cannot rely on this mechanism.
// For those queries, the connector generates its own token containing the Id of the last returned record.
type NextPageToken struct {
	// Value is the original next-page token provided through ReadParams.
	Value string
	// AfterId is populated when Value contains an internally generated
	// after-id token. It identifies the last record returned by the previous
	// query and is used to resume reading with an Id-based WHERE condition via buildReadSOQL().
	AfterId string
}

// NewNextPageToken parses a common.NextPageToken into its Salesforce-specific
// representation. It preserves the original token and extracts the last
// record Id when the token uses the internal after-id format.
func NewNextPageToken(nextPage common.NextPageToken) (*NextPageToken, error) {
	afterID, err := parseAfterIDPageToken(nextPage)
	if err != nil {
		return nil, err
	}

	return &NextPageToken{
		Value:   nextPage.String(),
		AfterId: afterID,
	}, nil
}

// parseAfterIDPageToken returns the Id a capped read resumes after,
// or an empty string when the token is not one made by continueCappedRead.
func parseAfterIDPageToken(token common.NextPageToken) (string, error) {
	afterID, ok := strings.CutPrefix(token.String(), afterIDPageTokenPrefix)
	if !ok {
		return "", nil
	}

	// The Id is placed in the SOQL as-is, so only accept a well-formed Salesforce Id.
	if !salesforceIDPattern.MatchString(afterID) {
		return "", fmt.Errorf("%w: %q", common.ErrNextPageInvalid, token)
	}

	return afterID, nil
}
