// Command forgotpassword is the Lambda entry point for the
// forgot-password route. It loads dependencies once at cold-start and
// dispatches API Gateway events to the handler in
// internal/forgotpassword.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/forgotpassword"
)

func main() {
	ctx := context.Background()
	opts, err := forgotpassword.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(forgotpassword.NewHandler(opts))
}
