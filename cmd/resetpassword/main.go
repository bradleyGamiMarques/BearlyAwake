// Command resetpassword is the Lambda entry point for the
// reset-password route. It loads dependencies once at cold-start and
// dispatches API Gateway events to the handler in
// internal/resetpassword.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/resetpassword"
)

func main() {
	ctx := context.Background()
	opts, err := resetpassword.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(resetpassword.NewHandler(opts))
}
