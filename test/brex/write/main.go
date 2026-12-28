package main

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/amp-labs/connectors"
	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/datautils"
	"github.com/amp-labs/connectors/providers/brex"
	connTest "github.com/amp-labs/connectors/test/brex"
	"github.com/amp-labs/connectors/test/utils"
	"github.com/amp-labs/connectors/test/utils/testscenario"
	"github.com/brianvoe/gofakeit/v6"
)

type payload struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetBrexConnector(ctx)

	name := "Connector test " + gofakeit.LetterN(8)
	updatedName := name + " (renamed)"

	testscenario.ValidateCreateUpdateDelete(ctx, wrapper{conn}, "departments",
		payload{
			Name:        name,
			Description: "Created by the Ampersand connector test script",
		},
		payload{
			Name: updatedName,
		},
		testscenario.CRUDTestSuite{
			ReadFields: datautils.NewSet("id", "name"),
			SearchBy: testscenario.Property{
				Key:   "name",
				Value: name,
			},
			RecordIdentifierKey: "id",
			UpdatedFields: map[string]string{
				"name": updatedName,
			},
		},
	)
}

// Brex connector does not implement delete.
// The wrapper calls DELETE /v2/departments/{id} directly, so the test cleans up after itself.
type wrapper struct {
	*brex.Connector
}

func (w wrapper) Delete(ctx context.Context, params connectors.DeleteParams) (*connectors.DeleteResult, error) {
	url, err := urlbuilder.New(w.ProviderInfo().BaseURL, "v2", params.ObjectName, params.RecordId)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := w.HTTPClient().Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, common.InterpretError(resp, nil)
	}

	return &connectors.DeleteResult{Success: true}, nil
}
