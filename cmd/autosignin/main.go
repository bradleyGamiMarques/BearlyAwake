// Command autosignin is the Lambda entry point for the auto-sign-in
// route. It loads dependencies once at cold-start and dispatches API
// Gateway events to the handler in internal/autosignin.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autosignin"
)

func main() {
	ctx := context.Background()
	opts, err := autosignin.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(autosignin.NewHandler(opts))
}
