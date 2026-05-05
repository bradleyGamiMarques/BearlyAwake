package auth

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

type handlerFunc func(ctx context.Context, deps Deps, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

var routes = map[string]handlerFunc{
	"/auth/sign-up":             handleSignUp,
	"/auth/confirm-sign-up":     handleConfirmSignUp,
	"/auth/resend-confirmation": handleResendConfirmation,
	"/auth/sign-in":             handleSignIn,
	"/auth/forgot-password":     handleForgotPassword,
	"/auth/reset-password":      handleResetPassword,
	"/auth/refresh":             handleRefresh,
	"/auth/sign-out":            handleSignOut,
}

// NewHandler returns the Lambda entry point bound to the given dependencies.
func NewHandler(deps Deps) func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		h, ok := routes[req.Resource]
		if !ok {
			return jsonError("NOT_FOUND", "Route not found", 404), nil
		}

		resp, err := h(ctx, deps, req)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "handler error",
				"resource", req.Resource,
				"status", apiErr.Status,
				"code", apiErr.Code,
				"error", err,
			)
			return jsonError(apiErr.Code, apiErr.Message, apiErr.Status), nil
		}
		return resp, nil
	}
}

func parseBody(req events.APIGatewayProxyRequest, dst any) error {
	return json.Unmarshal([]byte(req.Body), dst)
}

func jsonResponse(status int, body any) events.APIGatewayProxyResponse {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       `{"error":{"code":"INTERNAL_ERROR","message":"Failed to marshal response"}}`,
		}
	}
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(bodyBytes),
	}
}

func jsonError(code, message string, status int) events.APIGatewayProxyResponse {
	return jsonResponse(status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
