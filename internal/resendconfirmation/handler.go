package resendconfirmation

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	resendconfirmationtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resendconfirmation/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/validators"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in ResendConfirmationCode
// would race the Lambda runtime's own deadline and the function would be
// killed mid-flight instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming it
// gives the constructor a tight return type and lets callers in
// cmd/resendconfirmation refer to the shape without restating the
// events.* signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is captured
// in the closure so the warm path doesn't re-read env vars or rebuild the
// AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in resendconfirmationtypes.ResendConfirmationCodeInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: resendconfirmationtypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.Email == nil {
			return jsonError(autherr.Error{Code: resendconfirmationtypes.ErrorCodeMissingEmail, Message: "Email is required.", Status: 400}), nil
		}
		if !validators.IsValidEmail(*in.Email) {
			return jsonError(autherr.Error{Code: resendconfirmationtypes.ErrorCodeInvalidEmail, Message: "Enter a valid email address.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := ResendConfirmationCode(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "resend-confirmation failed",
				"resource", req.Resource,
				"status", apiErr.Status,
				"code", apiErr.Code,
				"error", err,
			)
			return jsonError(apiErr), nil
		}
		return jsonResponse(200, out), nil
	}
}

// jsonResponse marshals body and wraps it in an API Gateway response. The
// json.Marshal error is intentionally discarded: every call site passes
// autherr.ErrorResponse or resendconfirmationtypes.ResendConfirmationCodeOutput,
// both of which are plain structs of strings/ints/pointers with no
// channels, functions, cycles, or custom MarshalJSON — so Marshal cannot
// fail here. If a future caller adds a marshal-unsafe type, the empty
// Body will surface in CloudWatch and that caller should be fixed rather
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
// Narrowed to the subset of exceptions ResendConfirmationCode can
// actually return: aliasing exceptions belong to ConfirmSignUp, and
// password/credential failures don't apply.
//
// NotAuthorizedException from ResendConfirmationCode signals "user is
// already CONFIRMED" — no code to resend, route them to /sign-in.
// UserNotFoundException maps to the same surface code so that flipping
// prevent_user_existence_errors on the user pool client doesn't change
// the wire behavior here.
func mapCognitoError(err error) autherr.Error {
	var (
		notAuthorized       *cognitoidptypes.NotAuthorizedException
		userNotFound        *cognitoidptypes.UserNotFoundException
		codeDeliveryFailure *cognitoidptypes.CodeDeliveryFailureException
		invalidParam        *cognitoidptypes.InvalidParameterException
		limitExceeded       *cognitoidptypes.LimitExceededException
		tooManyRequests     *cognitoidptypes.TooManyRequestsException
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return autherr.Error{Code: resendconfirmationtypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return autherr.Error{Code: resendconfirmationtypes.ErrorCodeAlreadyConfirmed, Message: "This account is already confirmed. Try signing in.", Status: 409}
	case errors.As(err, &codeDeliveryFailure):
		return autherr.Error{Code: resendconfirmationtypes.ErrorCodeCodeDeliveryFailure, Message: "We couldn't send the code. Please try again.", Status: 502}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return autherr.Error{Code: resendconfirmationtypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		return autherr.Error{Code: resendconfirmationtypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	}

	return autherr.Error{Code: resendconfirmationtypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
