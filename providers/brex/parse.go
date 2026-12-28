package brex

import (
	"net/url"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

// nextRecordsURL returns the request URL with Brex's next_cursor, so the next page keeps the same
// filters and page size. Brex sets next_cursor to null on the last page.
func nextRecordsURL(objectName string, requestURL *url.URL) common.NextPageFunc {
	return func(node *ajson.Node) (string, error) {
		if unpaginatedObjects.Has(objectName) {
			return "", nil
		}

		cursor, err := jsonquery.New(node).StrWithDefault("next_cursor", "")
		if err != nil || cursor == "" {
			return "", err
		}

		nextURL, err := urlbuilder.FromRawURL(requestURL)
		if err != nil {
			return "", err
		}

		nextURL.WithQueryParam("cursor", cursor)

		return nextURL.String(), nil
	}
}
