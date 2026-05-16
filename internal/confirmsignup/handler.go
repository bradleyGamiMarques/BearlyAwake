package confirmsignup

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	confirmsignuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/confirmsignup/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/validators"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in ConfirmSignUp would
// race the Lambda runtime's own deadline and the function would be
// killed mid-flight instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming it
// gives the constructor a tight return type and lets callers in
// cmd/confirmsignup refer to the shape without restating the events.*
// signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is captured
// in the closure so the warm path doesn't re-read env vars or rebuild the
// AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in confirmsignuptypes.ConfirmSignUpInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: confirmsignuptypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.Email == nil {
			return jsonError(autherr.Error{Code: confirmsignuptypes.ErrorCodeMissingEmail, Message: "Email is required.", Status: 400}), nil
		}
		if !validators.IsValidEmail(*in.Email) {
			return jsonError(autherr.Error{Code: confirmsignuptypes.ErrorCodeInvalidEmail, Message: "Enter a valid email address.", Status: 400}), nil
		}
		if in.Code == nil {
			return jsonError(autherr.Error{Code: confirmsignuptypes.ErrorCodeMissingCode, Message: "Confirmation code is required.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := ConfirmSignUp(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "confirm-sign-up failed",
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
// autherr.ErrorResponse or confirmsignuptypes.ConfirmSignUpOutput, both of
// which are plain structs of strings/ints/pointers with no channels,
// functions, cycles, or custom MarshalJSON — so Marshal cannot fail here.
// If a future caller adds a marshal-unsafe type, the empty Body will
// surface in CloudWatch and that caller should be fixed rather than
// handled here.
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
// Narrowed to the subset of exceptions ConfirmSignUp can actually return:
// password-policy / sign-in exceptions (InvalidPassword,
// UserNotConfirmed, etc.) are unreachable from this operation.
//
// NotAuthorizedException from ConfirmSignUp signals "user is already in
// CONFIRMED state" — distinct enough from credential failures that the
// UI can route the user straight to /sign-in instead of asking for a
// fresh code. UserNotFoundException maps to the same surface code so
// that flipping prevent_user_existence_errors on the user pool client
// doesn't change the wire behavior here.
func mapCognitoError(err error) autherr.Error {
	var (
		codeMismatch    *cognitoidptypes.CodeMismatchException
		expiredCode     *cognitoidptypes.ExpiredCodeException
		tooManyFailed   *cognitoidptypes.TooManyFailedAttemptsException
		aliasExists     *cognitoidptypes.AliasExistsException
		notAuthorized   *cognitoidptypes.NotAuthorizedException
		userNotFound    *cognitoidptypes.UserNotFoundException
		invalidParam    *cognitoidptypes.InvalidParameterException
		limitExceeded   *cognitoidptypes.LimitExceededException
		tooManyRequests *cognitoidptypes.TooManyRequestsException
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &codeMismatch):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeCodeMismatch, Message: "That code isn't right. Try again.", Status: 400}
	case errors.As(err, &expiredCode):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeCodeExpired, Message: "That code has expired. Request a new one.", Status: 400}
	case errors.As(err, &aliasExists):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeAliasExists, Message: "An account with this email already exists.", Status: 409}
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeAlreadyConfirmed, Message: "This account is already confirmed. Try signing in.", Status: 409}
	case errors.As(err, &tooManyFailed), errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		return autherr.Error{Code: confirmsignuptypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	}

	return autherr.Error{Code: confirmsignuptypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
