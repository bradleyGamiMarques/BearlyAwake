package resetpassword

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	resetpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resetpassword/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/validators"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in ConfirmForgotPassword
// would race the Lambda runtime's own deadline and the function would
// be killed mid-flight instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming
// it gives the constructor a tight return type and lets callers in
// cmd/resetpassword refer to the shape without restating the events.*
// signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is
// captured in the closure so the warm path doesn't re-read env vars or
// rebuild the AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in resetpasswordtypes.ResetPasswordInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.Email == nil {
			return jsonError(autherr.Error{Code: resetpasswordtypes.ErrorCodeMissingEmail, Message: "Email is required.", Status: 400}), nil
		}
		if !validators.IsValidEmail(*in.Email) {
			return jsonError(autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidEmail, Message: "Enter a valid email address.", Status: 400}), nil
		}
		if in.Code == nil || *in.Code == "" {
			return jsonError(autherr.Error{Code: resetpasswordtypes.ErrorCodeMissingCode, Message: "Confirmation code is required.", Status: 400}), nil
		}
		if in.NewPassword == nil || *in.NewPassword == "" {
			return jsonError(autherr.Error{Code: resetpasswordtypes.ErrorCodeMissingNewPassword, Message: "New password is required.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := ResetPassword(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "reset-password failed",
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

// jsonResponse marshals body and wraps it in an API Gateway response.
// The json.Marshal error is intentionally discarded: every call site
// passes autherr.ErrorResponse or resetpasswordtypes.ResetPasswordOutput,
// both of which are plain structs of strings/ints/pointers with no
// channels, functions, cycles, or custom MarshalJSON — so Marshal cannot
// fail here. If a future caller adds a marshal-unsafe type, the empty
// Body will surface in CloudWatch and that caller should be fixed
// rather than handled here.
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
// Narrowed to the subset of exceptions ConfirmForgotPassword can
// actually return.
//
// CodeMismatchException / ExpiredCodeException are the dominant
// user-driven failures and get distinct surface codes so the UI can
// distinguish "try again" from "request a new code". UserNotFoundException
// and NotAuthorizedException both collapse to INVALID_CODE — Cognito
// returns NotAuthorized when no reset is in flight, and folding
// UserNotFound here keeps wire behavior stable regardless of
// prevent_user_existence_errors without leaking account enumeration.
func mapCognitoError(err error) autherr.Error {
	var (
		codeMismatch    *cognitoidptypes.CodeMismatchException
		expiredCode     *cognitoidptypes.ExpiredCodeException
		invalidPassword *cognitoidptypes.InvalidPasswordException
		notAuthorized   *cognitoidptypes.NotAuthorizedException
		userNotFound    *cognitoidptypes.UserNotFoundException
		invalidParam    *cognitoidptypes.InvalidParameterException
		limitExceeded   *cognitoidptypes.LimitExceededException
		tooManyRequests *cognitoidptypes.TooManyRequestsException
		tooManyAttempts *cognitoidptypes.TooManyFailedAttemptsException
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &codeMismatch):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidCode, Message: "That code isn't right. Try again.", Status: 400}
	case errors.As(err, &expiredCode):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeExpiredCode, Message: "That code has expired. Request a new one.", Status: 400}
	case errors.As(err, &invalidPassword):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidPassword, Message: "Password doesn't meet the requirements.", Status: 400}
	case errors.As(err, &notAuthorized), errors.As(err, &userNotFound):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidCode, Message: "That code isn't right. Try again.", Status: 400}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests), errors.As(err, &tooManyAttempts):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		return autherr.Error{Code: resetpasswordtypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	}

	return autherr.Error{Code: resetpasswordtypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
