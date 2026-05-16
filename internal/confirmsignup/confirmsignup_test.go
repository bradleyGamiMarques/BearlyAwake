package confirmsignup

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/autherr"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"

	confirmsignuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/confirmsignup/types"
)

// mockCognito is a hand-written test double satisfying
// cognitoConfirmSignUpAPI. ConfirmSignUpFn lets each test case decide
// what the SDK call returns.
type mockCognito struct {
	ConfirmSignUpFn func(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error)
}

func (m *mockCognito) ConfirmSignUp(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
	return m.ConfirmSignUpFn(ctx, in)
}

// newHandlerWithMock wires a mockCognito into Options and returns the
// Lambda Handler under test.
func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:  m,
		ClientID: "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with an
// empty JSON object body. Verify the SDK call received ClientID, email
// as Username, and the 6-digit code as ConfirmationCode.
func TestNewHandler_Success(t *testing.T) {
	mock := &mockCognito{
		ConfirmSignUpFn: func(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Username), "user@example.com"; got != want {
				t.Errorf("Username = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.ConfirmationCode), "123456"; got != want {
				t.Errorf("ConfirmationCode = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ConfirmSignUpOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email": "user@example.com", "code":"123456"}`,
	})

	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}

	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}

	var out confirmsignuptypes.ConfirmSignUpOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if got, want := out, (confirmsignuptypes.ConfirmSignUpOutput{}); got != want {
		t.Fatalf("out = %v, want %v", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL, INVALID_EMAIL, MISSING_CODE. Each case must return 400
// with the matching ErrorCode and must NOT invoke the mock's ConfirmSignUp.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{name: "invalid body", body: `{not json`, wantCode: confirmsignuptypes.ErrorCodeInvalidBody},
		{name: "missing email", body: `{"code":"123456"}`, wantCode: confirmsignuptypes.ErrorCodeMissingEmail},
		{name: "invalid email", body: `{"email":"not-an-email", "code":"123456"}`, wantCode: confirmsignuptypes.ErrorCodeInvalidEmail},
		{name: "missing code", body: `{"email":"user@example.com"}`, wantCode: confirmsignuptypes.ErrorCodeMissingCode},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ConfirmSignUpFn: func(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
					t.Fatalf("ConfirmSignUp should not be called when validation fails body %s", tc.body)
					return nil, nil
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: tc.body})
			if err != nil {
				t.Errorf("handler returned error %v", err)
				return
			}
			var envelope autherr.ErrorResponse
			if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
				t.Errorf("json.Unmarshal(resp.Body) = %v, body = %s", err, resp.Body)
				return
			}
			if got, want := envelope.Error.Code, tc.wantCode; got != want {
				t.Errorf("error.Cody = %q, want %q", got, want)
			}
		})
	}
}

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps to
// the expected ErrorCode + HTTP status. Cover at minimum:
//   - CodeMismatchException        → CODE_MISMATCH (400)
//   - ExpiredCodeException         → CODE_EXPIRED (400)
//   - AliasExistsException         → ALIAS_EXISTS (409)
//   - NotAuthorizedException       → ALREADY_CONFIRMED (409)
//   - UserNotFoundException        → ALREADY_CONFIRMED (409) (collapsed
//     by prevent_user_existence_errors)
//   - TooManyFailedAttemptsException → RATE_LIMITED (429)
//   - LimitExceededException       → RATE_LIMITED (429)
//   - TooManyRequestsException     → RATE_LIMITED (429)
//   - InvalidParameterException    → INVALID_PARAMETER (400)
//   - unknown error                → INTERNAL_ERROR (500)
//   - context.DeadlineExceeded     → TIMEOUT (504)
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email": "user@example.com", "code": "123456"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantMsg    string
		wantStatus int
	}{
		{
			name:       "code mismatch",
			sdkError:   &cognitoidptypes.CodeMismatchException{},
			wantCode:   confirmsignuptypes.ErrorCodeCodeMismatch,
			wantStatus: 400,
		},
		{
			name:       "expired code",
			sdkError:   &cognitoidptypes.ExpiredCodeException{},
			wantCode:   confirmsignuptypes.ErrorCodeCodeExpired,
			wantStatus: 400,
		},
		{
			name:       "alias exists",
			sdkError:   &cognitoidptypes.AliasExistsException{},
			wantCode:   confirmsignuptypes.ErrorCodeAliasExists,
			wantStatus: 409,
		},
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   confirmsignuptypes.ErrorCodeAlreadyConfirmed,
			wantStatus: 409,
		},
		{
			name:       "user not found",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   confirmsignuptypes.ErrorCodeAlreadyConfirmed,
			wantStatus: 409,
		},
		{
			name:       "too many failed attempts",
			sdkError:   &cognitoidptypes.TooManyFailedAttemptsException{},
			wantCode:   confirmsignuptypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   confirmsignuptypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   confirmsignuptypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   confirmsignuptypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   confirmsignuptypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   confirmsignuptypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		mock := &mockCognito{
			ConfirmSignUpFn: func(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
				return nil, tc.sdkError
			},
		}
		h := newHandlerWithMock(mock)

		resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/confirm-sign-up"})
		if err != nil {
			t.Errorf("handler returned error %v", err)
			return
		}
		if got, want := resp.StatusCode, tc.wantStatus; got != want {
			t.Errorf("StatusCode = %d, want %d, body %s", got, want, body)
			return
		}
		var envelope autherr.ErrorResponse
		if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
			t.Errorf("json.Unmarshal(resp.Body) = %v, body %s", err, resp.Body)
			return
		}
		if got, want := envelope.Error.Code, tc.wantCode; got != want {
			t.Errorf("error.Code = %q, want %q", got, want)
		}
		if tc.wantMsg != "" {
			if got, want := envelope.Error.Message, tc.wantMsg; got != want {
				t.Errorf("error.Message = %q, want %q", got, want)
			}
		}
	}
}

// TestNewHandler_SendsSecretHash proves the ConfirmSignUp call carries
// the SECRET_HASH Cognito requires from a confidential app client:
// base64(HMAC-SHA256(clientSecret, username + clientID)). The expected
// value is recomputed via cognitosecret.Hash rather than hardcoded
// because cognitosecret.Hash is itself pinned against an
// openssl-derived vector in internal/cognitosecret/secret_test.go, so
// chaining off it confirms the wiring uses the same algorithm without
// duplicating the test vector.
func TestNewHandler_SendsSecretHash(t *testing.T) {
	const (
		clientID = "5lb8cms2a7di4fntltest11111"
		email    = "user@example.com"
		secret   = "swordfish"
		body     = `{"email":"user@example.com","code":"123456"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		ConfirmSignUpFn: func(_ context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
			if got := aws.ToString(in.SecretHash); got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ConfirmSignUpOutput{}, nil
		},
	}

	h := NewHandler(Options{
		Cognito:      mock,
		ClientID:     clientID,
		ClientSecret: secret,
	})

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}
}

// TestNewHandler_PassesSessionToCognito: when the request body
// includes a "session" string (the auth-chain handle returned by
// /auth/sign-up), the handler must pass it through to the SDK's
// ConfirmSignUpInput.Session field so Cognito treats the call as the
// second leg of the post-sign-up auto-sign-in chain.
func TestNewHandler_PassesSessionToCognito(t *testing.T) {
	const wantSession = "test-signup-session-abcdefghij"

	var observedSession *string
	mock := &mockCognito{
		ConfirmSignUpFn: func(_ context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
			observedSession = in.Session
			return &cognitoidentityprovider.ConfirmSignUpOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	if _, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","code":"123456","session":"test-signup-session-abcdefghij"}`,
	}); err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := aws.ToString(observedSession), wantSession; got != want {
		t.Errorf("SDK Session = %q, want %q", got, want)
	}
}

// TestNewHandler_RoundTripsResponseSession: when Cognito returns a
// Session in ConfirmSignUpOutput, the handler must include it
// verbatim in the JSON response body so the frontend can hand it to
// the auto-sign-in Lambda's InitiateAuth(USER_AUTH) call.
func TestNewHandler_RoundTripsResponseSession(t *testing.T) {
	const wantSession = "test-confirm-session-zyxwvutsrqponml"
	mock := &mockCognito{
		ConfirmSignUpFn: func(context.Context, *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
			return &cognitoidentityprovider.ConfirmSignUpOutput{
				Session: aws.String(wantSession),
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","code":"123456"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}

	var out confirmsignuptypes.ConfirmSignUpOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if got, want := aws.ToString(out.Session), wantSession; got != want {
		t.Errorf("Session = %q, want %q", got, want)
	}
}

// TestNewHandler_AppliesResponseHeadroom: the handler must derive a
// shorter deadline from the inherited Lambda context, reserving
// responseHeadroom so the response path completes before the runtime
// kills the function. Verified by capturing the deadline observed by the
// SDK mock and comparing it to parentDeadline - responseHeadroom.
func TestNewHandler_AppliesResponseHeadroom(t *testing.T) {
	parentDeadline := time.Now().Add(5 * time.Second)

	var (
		observedDeadline time.Time
		observedOk       bool
	)

	mock := &mockCognito{
		ConfirmSignUpFn: func(ctx context.Context, in *cognitoidentityprovider.ConfirmSignUpInput) (*cognitoidentityprovider.ConfirmSignUpOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.ConfirmSignUpOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email": "user@example.com", "code": "123456"}`,
	}); err != nil {
		t.Fatalf("handler returned error %v", err)
	}

	if !observedOk {
		t.Fatalf("SDK ctx had no deadline; want one derived from parent")
	}

	if got, want := observedDeadline, parentDeadline.Add(-responseHeadroom); !got.Equal(want) {
		t.Errorf("SDK ctx deadline = %v, want %v", got, want)
	}
}
