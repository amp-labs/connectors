package housecallpro

import (
	"context"

	"github.com/amp-labs/amp-common/simultaneously"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/jsonquery"
	"github.com/amp-labs/connectors/providers/housecallPro/metadata"
)

// maxConcurrentRecordFetch caps concurrent per-id fetches.
const maxConcurrentRecordFetch = 4

func (c *Connector) urlPathForRecordByID(objectName string) (string, error) {
	if objectName == "invoices" {
		return "/api/invoices", nil
	}

	return metadata.Schemas.FindURLPath(c.Module(), objectName)
}

// GetRecordsByIds implements connectors.BatchRecordReaderConnector.
func (c *Connector) GetRecordsByIds( //nolint:revive
	ctx context.Context,
	objectName string,
	recordIDs []string,
	fields []string,
	associations []string,
) (*common.BatchReadResult, error) {
	path, err := c.urlPathForRecordByID(objectName)
	if err != nil {
		return nil, err
	}

	marshal := readhelper.MakeGetMarshaledDataWithId(readIDFieldByObject.Get(objectName))

	result := common.NewBatchReadResult([]common.ReadResultRow{})

	// Fetches each id concurrently. Rows are added in the order their fetches finish.
	// Each job marks its own index, so ids whose fetch never started can be reported below.
	ran := make([]bool, len(recordIDs))
	jobs := make([]simultaneously.Job, len(recordIDs))

	// Build one job per id that adds its row or its failure to the result.
	for i, recordID := range recordIDs {
		jobs[i] = func(ctx context.Context) error {
			ran[i] = true

			rows, err := c.fetchSingleRecord(ctx, path, recordID, fields, marshal)
			if err != nil {
				result.AddFailure(recordID, err)

				return nil
			}

			extractAssociations(objectName, associations, rows)
			result.AddSuccess(rows...)

			// Never fails the job, so one failed id does not stop the others.
			return nil
		}
	}

	doErr := simultaneously.DoCtx(ctx, maxConcurrentRecordFetch, jobs...)

	// Report the ids whose fetch never started because the context ended first.
	for i, recordID := range recordIDs {
		if !ran[i] {
			result.AddFailure(recordID, doErr)
		}
	}

	return result, result.Err()
}

// fetchSingleRecord fetches one record by id and marshals it into rows.
func (c *Connector) fetchSingleRecord(
	ctx context.Context,
	path, recordID string,
	fields []string,
	marshal common.MarshalFunc,
) ([]common.ReadResultRow, error) {
	url, err := urlbuilder.New(c.ProviderInfo().BaseURL, path)
	if err != nil {
		return nil, err
	}

	url.AddPath(recordID)

	resp, err := c.JSONHTTPClient().Get(ctx, url.String())
	if err != nil {
		return nil, err
	}

	body, ok := resp.Body()
	if !ok {
		return nil, common.ErrEmptyJSONHTTPResponse
	}

	recordMap, err := jsonquery.Convertor.ObjectToMap(body)
	if err != nil {
		return nil, err
	}

	return marshal([]map[string]any{recordMap}, fields)
}
