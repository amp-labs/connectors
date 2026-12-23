package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	connTest "github.com/amp-labs/connectors/test/brex"
	"github.com/amp-labs/connectors/test/utils"
)

func main() {
	ctx, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()

	utils.SetupLogging()

	conn := connTest.GetBrexConnector(ctx)

	m, err := conn.ListObjectMetadata(ctx, []string{
		"users",
		"cards",
		"expenses/card",
		"transactions/card/primary",
	})
	if err != nil {
		log.Fatal(err)
	}

	utils.DumpJSON(m, os.Stdout)
}
