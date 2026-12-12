package reply

import (
	"context"
	"fmt"
	"strings"

	"github.com/amp-labs/amp-common/simultaneously"
	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/spyzhov/ajson"
)

var _ connectors.BatchRecordReaderConnector = &Connector{}

// recordObjects lists the objects that have a get-by-id endpoint: GET /v3/{object}/{id}.
// https://docs.reply.io/api-reference/contacts/get-a-contact
//
//nolint:gochecknoglobals
var recordObjects = datautils.NewStringSet(
	objectContacts,
	"contact-accounts",
	objectSequences,
	objectEmailAccounts,
	objectLinkedInAccount,
)

// maxConcurrentRecordFetch caps concurrent per-id fetches. Reply allows 100 requests per minute and
// each id is one request, so ids refused with a 429 are reported as rate_limited failures.
const maxConcurrentRecordFetch = 4

// GetRecordsByIds fetches full records from Reply for a specific set of IDs. Reply has no batch
// endpoint, so it makes one GET per id, concurrently, and always fetches every id.
//
// An id that could not be fetched is reported in the result's Failures with its reason, and the
// rows that did resolve are still returned, in the order their fetches finished. An id that no
// longer exists is a not-found failure and does not produce an error; any other failure is also
// returned, joined, as the error. Each row is built the way Read builds it.
func (c *Connector) GetRecordsByIds( //nolint:revive
	ctx context.Context,
	objectName string,
	recordIds []string,
	fields []string,
	_ []string,
) (*common.BatchReadResult, error) {
	objectName = strings.ToLower(objectName)

	if !recordObjects.Has(objectName) {
		return nil, fmt.Errorf("%w: %s", common.ErrGetRecordNotSupportedForObject, objectName)
	}

	if len(recordIds) == 0 {
		return common.NewBatchReadResult([]common.ReadResultRow{}), nil
	}

	result := common.NewBatchReadResult([]common.ReadResultRow{})

	// Each job marks its own index, so ids whose fetch never started can be reported below.
	ran := make([]bool, len(recordIds))
	jobs := make([]simultaneously.Job, len(recordIds))

	// Build one job per id that adds its row or its failure to the result.
	for i, recordID := range recordIds {
		jobs[i] = func(ctx context.Context) error {
			ran[i] = true

			rows, err := c.fetchRows(ctx, objectName, recordID, fields)
			if err != nil {
				result.AddFailure(recordID, err)
			} else {
				result.AddSuccess(rows...)
			}

			// Never fails the job, so one failed id does not stop the others.
			return nil
		}
	}

	doErr := simultaneously.DoCtx(ctx, maxConcurrentRecordFetch, jobs...)

	// Report the ids whose fetch never started because the context ended first.
	for i, recordID := range recordIds {
		if !ran[i] {
			result.AddFailure(recordID, doErr)
		}
	}

	return result, result.Err()
}

// fetchRows fetches one record by id and builds its rows.
func (c *Connector) fetchRows(
	ctx context.Context,
	objectName, recordID string,
	fields []string,
) ([]common.ReadResultRow, error) {
	record, err := c.fetchRecord(ctx, objectName, recordID)
	if err != nil {
		return nil, err
	}

	// Built per fetch: the marshal function lazily assigns captured state on first use, so one
	// instance must not be shared between the concurrent fetches.
	marshal := readhelper.MakeMarshaledDataFuncWithId(nil, readhelper.NewIdField("id"))

	rows, err := marshal([]*ajson.Node{record}, fields)
	if err != nil {
		return nil, fmt.Errorf("parse %s/%s: %w", objectName, recordID, err)
	}

	return rows, nil
}

func (c *Connector) fetchRecord(ctx context.Context, objectName, recordID string) (*ajson.Node, error) {
	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, apiVersion, objectName, recordID)
	if err != nil {
		return nil, err
	}

	response, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	body, ok := response.Body()
	if !ok {
		return nil, common.ErrEmptyJSONHTTPResponse
	}

	return body, nil
}
