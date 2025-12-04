// Package helloworld provides a lambda handler for the
// helloworld endpoint behind APIGateway V2.
package helloworld

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/env"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/logging"
	"net/http"
)

func Handler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	logging.LogAPIGatewayProxyRequest(ctx, event, "handling hello world request")

	headers := map[string]string{
		"Content-Type":                "application/json",
		"Content-Language":            "en",
		"Access-Control-Allow-Origin": env.AllowedOrigin(),
	}
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message": "Hello World!"}`,
		Headers:    headers,
		MultiValueHeaders: map[string][]string{
			"Access-Control-Allow-Methods": {"GET", "OPTIONS"},
			"Access-Control-Allow-Headers": {"Content-Type", "Authorization"},
		},
		IsBase64Encoded: false,
	}, nil
}
