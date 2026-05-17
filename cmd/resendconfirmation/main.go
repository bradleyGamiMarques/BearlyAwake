// Command resendconfirmation is the Lambda entry point for the
// resend-confirmation route. It loads dependencies once at cold-start
// and dispatches API Gateway events to the handler in
// internal/resendconfirmation.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/resendconfirmation"
)

func main() {
	ctx := context.Background()
	opts, err := resendconfirmation.LoadOptions(ctx)
	if err != nil {
		slog.Error("failed to load options", "error", err)
		os.Exit(1)
	}
	lambda.Start(resendconfirmation.NewHandler(opts))
}
