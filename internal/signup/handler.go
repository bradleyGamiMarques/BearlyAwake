package signup

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	signuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signup/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/validators"
)

// responseHeadroom is the slice of the Lambda budget we reserve for
// marshalling the response and returning it to API Gateway after the
// Cognito call finishes. Without it, a timeout in SignUp would race the
// Lambda runtime's own deadline and the function would be killed mid-flight
// instead of returning a structured 504.
const responseHeadroom = 500 * time.Millisecond

// Handler is the Lambda entry signature returned by NewHandler. Naming it
// gives the constructor a tight return type and lets callers in cmd/signup
// refer to the shape without restating the events.* signature.
type Handler func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// NewHandler returns the Lambda entry point bound to opts. opts is captured
// in the closure so the warm path doesn't re-read env vars or rebuild the
// AWS config — that work happens once at cold-start in main.
func NewHandler(opts Options) Handler {
	return func(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var in signuptypes.SignUpInput
		if err := json.Unmarshal([]byte(req.Body), &in); err != nil {
			return jsonError(autherr.Error{Code: signuptypes.ErrorCodeInvalidBody, Message: "Could not parse request body.", Status: 400}), nil
		}
		if in.Email == nil {
			return jsonError(autherr.Error{Code: signuptypes.ErrorCodeMissingEmail, Message: "Email is required.", Status: 400}), nil
		}
		if !validators.IsValidEmail(*in.Email) {
			return jsonError(autherr.Error{Code: signuptypes.ErrorCodeInvalidEmail, Message: "Enter a valid email address.", Status: 400}), nil
		}
		if in.Password == nil {
			return jsonError(autherr.Error{Code: signuptypes.ErrorCodeMissingPassword, Message: "Password is required.", Status: 400}), nil
		}

		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline.Add(-responseHeadroom))
			defer cancel()
		}

		out, err := SignUp(ctx, opts, in)
		if err != nil {
			apiErr := mapCognitoError(err)
			slog.ErrorContext(ctx, "sign-up failed",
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
// autherr.ErrorResponse or signuptypes.SignUpOutput, both of which are plain
// structs of strings/ints/pointers with no channels, functions, cycles, or
// custom MarshalJSON — so Marshal cannot fail here. If a future caller adds
// a marshal-unsafe type, the empty Body will surface in CloudWatch and that
// caller should be fixed rather than handled here.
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
// Narrowed to the subset of exceptions SignUp can actually return: the
// auth-flow exceptions (NotAuthorized, UserNotConfirmed, CodeMismatch,
// etc.) are unreachable from this operation.
func mapCognitoError(err error) autherr.Error {
	var (
		usernameExists  *cognitoidptypes.UsernameExistsException
		invalidPassword *cognitoidptypes.InvalidPasswordException
		invalidParam    *cognitoidptypes.InvalidParameterException
		limitExceeded   *cognitoidptypes.LimitExceededException
		tooManyRequests *cognitoidptypes.TooManyRequestsException
	)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return autherr.Error{Code: signuptypes.ErrorCodeTimeout, Message: "The request timed out. Please try again.", Status: 504}
	case errors.As(err, &usernameExists):
		return autherr.Error{Code: signuptypes.ErrorCodeUsernameExists, Message: "An account with this email already exists.", Status: 409}
	case errors.As(err, &invalidPassword):
		return autherr.Error{Code: signuptypes.ErrorCodeInvalidPassword, Message: "Password doesn't meet the requirements.", Status: 400}
	case errors.As(err, &limitExceeded), errors.As(err, &tooManyRequests):
		return autherr.Error{Code: signuptypes.ErrorCodeRateLimited, Message: "Too many attempts. Wait a moment and try again.", Status: 429}
	case errors.As(err, &invalidParam):
		// Cognito returns InvalidParameterException (not
		// InvalidPasswordException) for some password-policy violations like
		// "password too short", formatted as
		// "Password did not conform with policy: <reason>". When we see
		// that exact prefix, surface the message under INVALID_PASSWORD so
		// the UI can route it to the password field, and strip the prefix
		// so the user sees just "<reason>" instead of the AWS-jargon
		// preamble. Any other InvalidParameterException falls through to
		// the generic INVALID_PARAMETER response.
		var msg string
		if invalidParam.Message != nil {
			msg = *invalidParam.Message
		}
		if after, ok := strings.CutPrefix(msg, "Password did not conform with policy: "); ok {
			return autherr.Error{Code: signuptypes.ErrorCodeInvalidPassword, Message: after, Status: 400}
		}
		return autherr.Error{Code: signuptypes.ErrorCodeInvalidParameter, Message: "One or more values are invalid.", Status: 400}
	}

	return autherr.Error{Code: signuptypes.ErrorCodeInternalError, Message: "Something went wrong. Please try again.", Status: 500}
}
