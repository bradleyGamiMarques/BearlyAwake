// Command refresh is the Lambda entry point for the refresh route. It
// loads dependencies once at cold-start and dispatches API Gateway
// events to the handler in internal/refresh.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/refresh"
)

func main() {
	ctx := context.Background()
	opts, err := refresh.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(refresh.NewHandler(opts))
}
