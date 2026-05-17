package refresh

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	refreshtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/refresh/types"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in InitiateAuth would
// race the Lambda runtime's own deadline and the function would be
// killed mid-flight instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming
// it gives the constructor a tight return type and lets callers in
// cmd/refresh refer to the shape without restating the events.*
// signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is
// captured in the closure so the warm path doesn't re-read env vars or
// rebuild the AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in refreshtypes.RefreshInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: refreshtypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.RefreshToken == nil || *in.RefreshToken == "" {
			return jsonError(autherr.Error{Code: refreshtypes.ErrorCodeMissingRefreshToken, Message: "refresh_token is required.", Status: 400}), nil
		}
		if in.Username == nil || *in.Username == "" {
			return jsonError(autherr.Error{Code: refreshtypes.ErrorCodeMissingUsername, Message: "username is required.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := Refresh(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "refresh failed",
				"resource", req.Resource,
				"status", apiErr.Status,
				"code", apiErr.Code,
				"error", err,
			)
			return jsonError(apiErr), nil
		}

		// A non-error response with no AuthenticationResult means Cognito
		// returned a challenge instead of fresh tokens — never the
		// expected shape for REFRESH_TOKEN_AUTH. Surface it as
		// REFRESH_FAILED (401) so the client signs the user out rather
		// than holding onto a zero-valued token bundle.
		if out.AuthenticationResult == nil {
			return jsonError(autherr.Error{Code: refreshtypes.ErrorCodeRefreshFailed, Message: "Could not refresh session.", Status: 401}), nil
		}
		return jsonResponse(200, out), nil
	}
}

// jsonResponse marshals body and wraps it in an API Gateway response.
// The json.Marshal error is intentionally discarded: every call site
// passes autherr.ErrorResponse or refreshtypes.RefreshOutput, both of
// which are plain structs of strings/ints/pointers with no channels,
// functions, cycles, or custom MarshalJSON — so Marshal cannot fail
// here. If a future caller adds a marshal-unsafe type, the empty Body
// will surface in CloudWatch and that caller should be fixed rather
// than handled here.
func jsonResponse(status int, body any) events.APIGatewayProxyResponse {
	b, _ := json.Marshal(body)
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}
}

func jsonError(err autherr.Error) events.APIGatewayProxyResponse {
	return jsonResponse(err.Status, autherr.ErrorResponse{Error: err})
}

// mapCognitoError translates an SDK error into an autherr.Error carrying
// both the wire fields and the HTTP status the handler should return.
// Narrowed to the subset of exceptions InitiateAuth/REFRESH_TOKEN_AUTH
// can actually return.
//
// NotAuthorizedException and UserNotFoundException both collapse to
// INVALID_REFRESH_TOKEN — Cognito returns NotAuthorized for revoked
// or expired tokens, and folding UserNotFound here keeps wire behavior
// stable regardless of prevent_user_existence_errors.
func mapCognitoError(err error) autherr.Error {
	var (
		notAuthorized   *cognitoidptypes.NotAuthorizedException
		userNotFound    *cognitoidptypes.UserNotFoundException
		invalidParam    *cognitoidptypes.InvalidParameterException
		tooManyRequests *cognitoidptypes.TooManyRequestsException
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return autherr.Error{Code: refreshtypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return autherr.Error{Code: refreshtypes.ErrorCodeInvalidRefreshToken, Message: "Your session has expired. Sign in again.", Status: 401}
	case errors.As(err, &tooManyRequests):
		return autherr.Error{Code: refreshtypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		return autherr.Error{Code: refreshtypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	}

	return autherr.Error{Code: refreshtypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
