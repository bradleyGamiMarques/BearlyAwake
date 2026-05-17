package signin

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
	signintypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signin/types"
)

// mockCognito is a hand-written test double satisfying cognitoSignInAPI.
// SignInFn lets each test case decide what the SDK call returns. The
// field is named after the package's operation rather than the SDK
// method (InitiateAuth) so test setup reads as the route under test.
type mockCognito struct {
	SignInFn func(ctx context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error)
}

func (m *mockCognito) InitiateAuth(ctx context.Context, in *cognitoidentityprovider.InitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.InitiateAuthOutput, error) {
	return m.SignInFn(ctx, in)
}

// newHandlerWithMock wires a mockCognito into Options and returns the
// Lambda Handler under test.
func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:  m,
		ClientID: "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with
// SignInOutput in the body. Verify the SDK call received ClientID, the
// USER_PASSWORD_AUTH flow, USERNAME + PASSWORD in AuthParameters, and a
// non-empty SECRET_HASH.
func TestNewHandler_Success(t *testing.T) {
	// newHandlerWithMock builds Options with ClientSecret = "" (zero
	// value), so the handler's SECRET_HASH is computed against an empty
	// secret. cognitosecret.Hash itself is pinned against an
	// openssl-derived vector in internal/cognitosecret/secret_test.go —
	// chaining off it here proves the handler reaches that helper with
	// the right inputs without re-testing the underlying crypto.
	wantHash := cognitosecret.Hash("user@example.com", "5lb8cms2a7di4fntltest11111", "")

	mock := &mockCognito{
		SignInFn: func(_ context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := in.AuthFlow, cognitoidptypes.AuthFlowTypeUserPasswordAuth; got != want {
				t.Errorf("AuthFlow = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["USERNAME"], "user@example.com"; got != want {
				t.Errorf("AuthParameters[USERNAME] = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["PASSWORD"], "hunter2!!"; got != want {
				t.Errorf("AuthParameters[PASSWORD] = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["SECRET_HASH"], wantHash; got != want {
				t.Errorf("AuthParameters[SECRET_HASH] = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.InitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken:  aws.String("access-token-redacted"),
					IdToken:      aws.String("id-token-redacted"),
					RefreshToken: aws.String("refresh-token-redacted"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","password":"hunter2!!"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out signintypes.SignInOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if out.AuthenticationResult == nil {
		t.Fatalf("AuthenticationResult is nil, want non-nil")
	}
	if got, want := aws.ToString(out.AuthenticationResult.AccessToken), "access-token-redacted"; got != want {
		t.Errorf("AccessToken = %q, want %q", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL (no email field), INVALID_EMAIL (bad format),
// MISSING_PASSWORD (no password or empty string). Each must return 400
// with the matching ErrorCode and must NOT invoke the mock's InitiateAuth.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: signintypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing email",
			body:     `{"password":"hunter2!!"}`,
			wantCode: signintypes.ErrorCodeMissingEmail,
		},
		{
			name:     "invalid email",
			body:     `{"email":"not-an-email","password":"hunter2!!"}`,
			wantCode: signintypes.ErrorCodeInvalidEmail,
		},
		{
			name:     "missing password field",
			body:     `{"email":"user@example.com"}`,
			wantCode: signintypes.ErrorCodeMissingPassword,
		},
		{
			name:     "empty password",
			body:     `{"email":"user@example.com","password":""}`,
			wantCode: signintypes.ErrorCodeMissingPassword,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignInFn: func(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
					t.Fatalf("InitiateAuth should not be called when validation fails body %s", tc.body)
					return nil, nil
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: tc.body})
			if err != nil {
				t.Errorf("handler returned error %v", err)
				return
			}
			if got, want := resp.StatusCode, 400; got != want {
				t.Errorf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
				return
			}
			var envelope autherr.ErrorResponse
			if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
				t.Errorf("json.Unmarshal(resp.Body) = %v body %s", err, resp.Body)
			}
			if got, want := envelope.Error.Code, tc.wantCode; got != want {
				t.Errorf("error.Code = %q, want %q", got, want)
			}
		})
	}
}

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps to
// the expected ErrorCode + HTTP status. Covers NotAuthorizedException
// and UserNotFoundException → INVALID_CREDENTIALS (401),
// UserNotConfirmedException → USER_NOT_CONFIRMED (403),
// PasswordResetRequiredException → PASSWORD_RESET_REQUIRED (403),
// TooManyRequestsException → RATE_LIMITED (429),
// InvalidParameterException → INVALID_PARAMETER (400), unknown error →
// INTERNAL_ERROR (500), context.DeadlineExceeded → TIMEOUT (504).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email":"user@example.com","password":"hunter2!!"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   signintypes.ErrorCodeInvalidCredentials,
			wantStatus: 401,
		},
		{
			name:       "user not found",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   signintypes.ErrorCodeInvalidCredentials,
			wantStatus: 401,
		},
		{
			name:       "user not confirmed",
			sdkError:   &cognitoidptypes.UserNotConfirmedException{},
			wantCode:   signintypes.ErrorCodeUserNotConfirmed,
			wantStatus: 403,
		},
		{
			name:       "password reset required",
			sdkError:   &cognitoidptypes.PasswordResetRequiredException{},
			wantCode:   signintypes.ErrorCodePasswordResetRequired,
			wantStatus: 403,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   signintypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   signintypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   signintypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   signintypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignInFn: func(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/sign-in"})
			if err != nil {
				t.Errorf("handler returned error %v", err)
				return
			}
			if got, want := resp.StatusCode, tc.wantStatus; got != want {
				t.Errorf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
				return
			}
			var envelope autherr.ErrorResponse
			if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
				t.Errorf("json.Unmarshal(resp.Body) = %v body %s", err, resp.Body)
				return
			}
			if got, want := envelope.Error.Code, tc.wantCode; got != want {
				t.Errorf("error.Code = %q, want %q", got, want)
			}
		})
	}
}

// TestNewHandler_SendsSecretHash proves the InitiateAuth call carries the
// SECRET_HASH Cognito requires from a confidential app client:
// base64(HMAC-SHA256(clientSecret, username + clientID)). Pin against
// cognitosecret.Hash so this test chains off
// internal/cognitosecret/secret_test.go without duplicating its
// openssl-derived vector.
func TestNewHandler_SendsSecretHash(t *testing.T) {
	const (
		clientID = "5lb8cms2a7di4fntltest11111"
		email    = "user@example.com"
		secret   = "swordfish"
		body     = `{"email":"user@example.com","password":"hunter2!!"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		SignInFn: func(_ context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			if got := in.AuthParameters["SECRET_HASH"]; got != want {
				t.Errorf("AuthParameters[SECRET_HASH] = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.InitiateAuthOutput{}, nil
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
		SignInFn: func(ctx context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.InitiateAuthOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","password":"hunter2!!"}`,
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
