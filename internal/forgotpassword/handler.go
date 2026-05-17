package forgotpassword

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	forgotpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/forgotpassword/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/validators"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in ForgotPassword would
// race the Lambda runtime's own deadline and the function would be
// killed mid-flight instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming
// it gives the constructor a tight return type and lets callers in
// cmd/forgotpassword refer to the shape without restating the events.*
// signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is
// captured in the closure so the warm path doesn't re-read env vars or
// rebuild the AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in forgotpasswordtypes.ForgotPasswordInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: forgotpasswordtypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.Email == nil {
			return jsonError(autherr.Error{Code: forgotpasswordtypes.ErrorCodeMissingEmail, Message: "Email is required.", Status: 400}), nil
		}
		if !validators.IsValidEmail(*in.Email) {
			return jsonError(autherr.Error{Code: forgotpasswordtypes.ErrorCodeInvalidEmail, Message: "Enter a valid email address.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := ForgotPassword(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "forgot-password failed",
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
// passes autherr.ErrorResponse or forgotpasswordtypes.ForgotPasswordOutput,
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
// Narrowed to the subset of exceptions ForgotPassword can actually return.
//
// NotAuthorizedException from ForgotPassword has a specific meaning:
// the user exists but has no verified delivery medium for the code
// (the verification step was never completed). Surface it as
// USER_NOT_CONFIRMED so the client routes to /confirm-sign-up.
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
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &notAuthorized):
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeUserNotConfirmed, Message: "Please confirm your email first.", Status: 403}
	case errors.As(err, &codeDeliveryFailure):
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeCodeDeliveryFailure, Message: "We couldn't send the code. Please try again.", Status: 502}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	case errors.As(err, &userNotFound):
		// Cognito's prevent_user_existence_errors=ENABLED prevents this
		// in practice — UserNotFoundException is folded into the
		// success path. Mapping it explicitly to INTERNAL_ERROR (not a
		// distinct USER_NOT_FOUND wire code) keeps wire behavior
		// stable if the setting is ever flipped, without leaking
		// account-enumeration signal.
		return autherr.Error{Code: forgotpasswordtypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
	}

	return autherr.Error{Code: forgotpasswordtypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
