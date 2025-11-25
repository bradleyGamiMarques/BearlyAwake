package logging

import (
	"context"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

// APIGatewayV2RequestAttrs returns a grouped slog.Attr containing core HTTP
// metadata from the API Gateway v2 request.
func APIGatewayV2RequestAttrs(event events.APIGatewayV2HTTPRequest) slog.Attr {
	return slog.Group("http",
		slog.String("path", event.RequestContext.HTTP.Path),
		slog.String("protocol", event.RequestContext.HTTP.Protocol),
		slog.String("method", event.RequestContext.HTTP.Method),
		slog.String("sourceIp", event.RequestContext.HTTP.SourceIP),
		slog.String("userAgent", event.RequestContext.HTTP.UserAgent),
	)
}

// LogAPIGatewayV2Request logs a structured message for an API Gateway v2
// invocation using a logger enriched with AWS Lambda context. It records
// core HTTP metadata including path, method, source IP, and user agent
// via APIGatewayV2RequestAttrs.
// The msg parameter is used as the log message for the entry.
func LogAPIGatewayV2Request(ctx context.Context, event events.APIGatewayV2HTTPRequest, msg string) {
	log := WithLambdaContext(ctx)

	log.LogAttrs(ctx, slog.LevelInfo, msg,
		APIGatewayV2RequestAttrs(event),
	)
}
