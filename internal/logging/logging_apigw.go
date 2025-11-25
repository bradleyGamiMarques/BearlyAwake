package logging

import (
	"context"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

// APIGatewayProxyRequestAttrs returns a grouped slog.Attr named "http"
// containing core HTTP metadata extracted from an API Gateway REST (v1)
// proxy request: path, protocol, method, source IP, and user agent.
func APIGatewayProxyRequestAttrs(event events.APIGatewayProxyRequest) slog.Attr {
	return slog.Group("http",
		slog.String("path", event.RequestContext.Path),
		slog.String("protocol", event.RequestContext.Protocol),
		slog.String("method", event.RequestContext.HTTPMethod),
		slog.String("sourceIp", event.RequestContext.Identity.SourceIP),
		slog.String("userAgent", event.RequestContext.Identity.UserAgent),
	)
}

// LogAPIGatewayProxyRequest logs a structured message for an API Gateway
// REST (v1) proxy invocation using a logger enriched with AWS Lambda
// context. It records core HTTP metadata including path, protocol, method,
// source IP, and user agent via APIGatewayProxyRequestAttrs. The msg
// parameter is used as the log message for the entry.
func LogAPIGatewayProxyRequest(ctx context.Context, event events.APIGatewayProxyRequest, msg string) {
	log := WithLambdaContext(ctx)

	log.LogAttrs(ctx, slog.LevelInfo, msg,
		APIGatewayProxyRequestAttrs(event),
	)
}
