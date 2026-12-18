package search

import (
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/spyzhov/ajson"
)

func nextSearchCursor(node *ajson.Node) (string, error) {
	cursor, err := jsonquery.New(node).StrWithDefault("cursor", "")
	if err != nil || cursor == "" {
		return "", err
	}

	hasMore, err := jsonquery.New(node).BoolWithDefault("has_more", true)
	if err != nil || !hasMore {
		return "", err
	}

	return cursor, nil
}
