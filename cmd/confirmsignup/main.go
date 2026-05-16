// Command confirmsignup is the Lambda entry point for the
// confirm-sign-up route. It loads dependencies once at cold-start and
// dispatches API Gateway events to the handler in
// internal/confirmsignup.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/confirmsignup"
)

func main() {
	ctx := context.Background()
	opts, err := confirmsignup.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(confirmsignup.NewHandler(opts))
}
