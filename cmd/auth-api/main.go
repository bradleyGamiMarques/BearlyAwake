// Command auth-api is the Lambda entry point for BearlyAwake's auth HTTP API.
// It loads dependencies once at cold-start and dispatches API Gateway events
// to handlers in internal/auth.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/auth"
)

func main() {
	ctx := context.Background()
	deps, err := auth.LoadDeps(ctx)
	if err != nil {
		slog.Error("failed to load deps", "error", err)
		os.Exit(1)
	}
	lambda.Start(auth.NewHandler(deps))
}
