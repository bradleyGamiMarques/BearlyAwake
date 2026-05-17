// Command signin is the Lambda entry point for the sign-in route. It
// loads dependencies once at cold-start and dispatches API Gateway
// events to the handler in internal/signin.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/signin"
)

func main() {
	ctx := context.Background()
	opts, err := signin.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(signin.NewHandler(opts))
}
