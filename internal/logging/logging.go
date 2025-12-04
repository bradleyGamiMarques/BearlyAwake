// Package logging sets the default logger to a structured JSON logger
// It provides a utility function for enriching logging output with
// lambdacontext
package logging

import (
	"context"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"log/slog"
	"os"
)

// logger is the process-wide logger. Configure once in init().
var logger *slog.Logger

func init() {
	// JSON handler writes on JSON object per line to stdout.
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	logger = slog.New(handler)

	slog.SetDefault(logger)
}

// WithLambdaContext returns a logger enriched with AWS Lambda metadata
// derived from the provided context. If the context does not contain
// Lambda information, it falls back to the base process-wide logger.
func WithLambdaContext(ctx context.Context) *slog.Logger {
	lc, ok := lambdacontext.FromContext(ctx)
	if !ok || lc == nil {
		return logger
	}

	return logger.With(buildLambdaAttrs(lc)...)
}

// buildLambdaArgs constructs a slice of arguments suitable for slog.Logger.With,
// containing core AWS Lambda metadata (request ID, function name, and version).
// It is intended to be used by WithLambdaContext
func buildLambdaAttrs(lc *lambdacontext.LambdaContext) []any {
	return []any{
		slog.String("requestId", lc.AwsRequestID),
		slog.String("functionName", lambdacontext.FunctionName),
		slog.String("functionVersion", lambdacontext.FunctionVersion),
	}
}
