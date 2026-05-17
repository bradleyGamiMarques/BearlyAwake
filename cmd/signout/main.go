// Command signout is the Lambda entry point for the sign-out route. It
// loads dependencies once at cold-start and dispatches API Gateway
// events to the handler in internal/signout.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/signout"
)

func main() {
	ctx := context.Background()
	opts, err := signout.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(signout.NewHandler(opts))
}
