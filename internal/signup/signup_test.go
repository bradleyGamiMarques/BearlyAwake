package signup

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
	signuptypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signup/types"
)

// mockCognito is a hand-written test double satisfying cognitoSignUpAPI.
// SignUpFn lets each test case decide what the SDK call returns.
type mockCognito struct {
	SignUpFn func(ctx context.Context, in *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error)
}

func (m *mockCognito) SignUp(ctx context.Context, in *cognitoidentityprovider.SignUpInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.SignUpOutput, error) {
	return m.SignUpFn(ctx, in)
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
// SignUpOutput in the body. Verify the SDK call received ClientID, email
// as Username, and one email UserAttribute.
func TestNewHandler_Success(t *testing.T) {
	mock := &mockCognito{
		SignUpFn: func(_ context.Context, in *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Username), "user@example.com"; got != want {
				t.Errorf("Username = %q, want %q", got, want)
			}
			if len(in.UserAttributes) != 1 || aws.ToString(in.UserAttributes[0].Name) != "email" {
				t.Errorf("UserAttributes = %+v, want one email attribute", in.UserAttributes)
			}
			return &cognitoidentityprovider.SignUpOutput{
				UserSub:       aws.String("a1b2c3d4-5678-90ab-cdef-TEST11111"),
				UserConfirmed: false,
				CodeDeliveryDetails: &cognitoidptypes.CodeDeliveryDetailsType{
					Destination:    aws.String("u***@example.com"),
					DeliveryMedium: cognitoidptypes.DeliveryMediumTypeEmail,
					AttributeName:  aws.String("email"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","password":"superSecretPassword123!"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d; body %s", got, want, resp.Body)
	}

	var out signuptypes.SignUpOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if got, want := aws.ToString(out.UserSub), "a1b2c3d4-5678-90ab-cdef-TEST11111"; got != want {
		t.Errorf("UserSub = %q, want %q", got, want)
	}
	if got, want := out.UserConfirmed, false; got != want {
		t.Errorf("UserConfirmed = %t, want %t", got, want)
	}
	if got := out.CodeDeliveryDetails; got == nil {
		t.Fatalf("CodeDeliveryDetails = %v, want non-nil", got)
	}
	if got, want := aws.ToString(out.CodeDeliveryDetails.Destination), "u***@example.com"; got != want {
		t.Errorf("CodeDeliveryDetails.Destination = %q, want %q", got, want)
	}
	if got, want := out.CodeDeliveryDetails.DeliveryMedium, cognitoidptypes.DeliveryMediumTypeEmail; got != want {
		t.Errorf("CodeDeliveryDetails.DeliveryMedium = %q, want %q", got, want)
	}
	if got, want := aws.ToString(out.CodeDeliveryDetails.AttributeName), "email"; got != want {
		t.Errorf("CodeDeliveryDetails.AttributeName = %q, want %q", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL, INVALID_EMAIL, MISSING_PASSWORD. Each case must return
// 400 with the matching ErrorCode and must NOT invoke the mock's SignUp.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{name: "invalid body", body: `{not json`, wantCode: signuptypes.ErrorCodeInvalidBody},
		{name: "missing email", body: `{"password": "superSecretPassword123!"}`, wantCode: signuptypes.ErrorCodeMissingEmail},
		{name: "invalid email", body: `{"email": "not-an-email", "password": "superSecretPassword123!"}`, wantCode: signuptypes.ErrorCodeInvalidEmail},
		{name: "missing password", body: `{"email": "user@example.com"}`, wantCode: signuptypes.ErrorCodeMissingPassword},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignUpFn: func(context.Context, *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
					t.Fatalf("SignUp should not be called when validation fails body %s", tc.body)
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
				t.Errorf("StatusCode = %d, want %d; body: %s", got, want, resp.Body)
				return
			}

			var envelope autherr.ErrorResponse
			if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
				t.Errorf("json.Unmarshal(resp.Body) = %v body = %s", err, resp.Body)
				return
			}
			if got, want := envelope.Error.Code, tc.wantCode; got != want {
				t.Errorf("error.Code = %q, want %q", got, want)
			}
		})
	}
}

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps to
// the expected ErrorCode + HTTP status. Covers UsernameExistsException
// (409), InvalidPasswordException (400), LimitExceededException (429),
// TooManyRequestsException (429), InvalidParameterException with
// "Password did not conform with policy:" prefix stripped → INVALID_PASSWORD,
// InvalidParameterException without the password keyword → INVALID_PARAMETER,
// unknown error → INTERNAL_ERROR (500).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email": "user@example.com", "password": "superSecretPassword123!"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantMsg    string
		wantStatus int
	}{
		{
			name:       "username exists",
			sdkError:   &cognitoidptypes.UsernameExistsException{},
			wantCode:   signuptypes.ErrorCodeUsernameExists,
			wantStatus: 409,
		},
		{
			name:       "invalid password",
			sdkError:   &cognitoidptypes.InvalidPasswordException{},
			wantCode:   signuptypes.ErrorCodeInvalidPassword,
			wantStatus: 400,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   signuptypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   signuptypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},

		{
			name:       "invalid parameter with policy prefix is stripped",
			sdkError:   &cognitoidptypes.InvalidParameterException{Message: aws.String("Password did not conform with policy: Password not long enough")},
			wantCode:   signuptypes.ErrorCodeInvalidPassword,
			wantMsg:    "Password not long enough",
			wantStatus: 400,
		},
		{
			name:       "invalid parameter without policy prefix",
			sdkError:   &cognitoidptypes.InvalidParameterException{Message: aws.String("Invalid email address format.")},
			wantCode:   signuptypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   signuptypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   signuptypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignUpFn: func(context.Context, *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/sign-up"})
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
			if tc.wantMsg != "" {
				if got, want := envelope.Error.Message, tc.wantMsg; got != want {
					t.Errorf("error.Message = %q, want %q", got, want)
				}
			}
		})
	}
}

// TestNewHandler_SendsSecretHash proves the SignUp call carries the
// SECRET_HASH Cognito requires from a confidential app client:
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
		body     = `{"email":"user@example.com","password":"superSecretPassword123!"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		SignUpFn: func(_ context.Context, in *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
			if got := aws.ToString(in.SecretHash); got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.SignUpOutput{
				UserSub: aws.String("a1b2c3d4-5678-90ab-cdef-TEST11111"),
			}, nil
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

// TestNewHandler_RoundTripsSession: when Cognito returns a Session in
// SignUpOutput (the post-sign-up auth-chain handle that powers
// auto-sign-in), the handler must include it verbatim in the JSON
// response body so the frontend can stash it for ConfirmSignUp +
// InitiateAuth(USER_AUTH).
func TestNewHandler_RoundTripsSession(t *testing.T) {
	const wantSession = "test-signup-session-abcdefghij"
	mock := &mockCognito{
		SignUpFn: func(context.Context, *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
			return &cognitoidentityprovider.SignUpOutput{
				UserSub: aws.String("a1b2c3d4-5678-90ab-cdef-TEST11111"),
				Session: aws.String(wantSession),
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","password":"superSecretPassword123!"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}

	var out signuptypes.SignUpOutput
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
		SignUpFn: func(ctx context.Context, _ *cognitoidentityprovider.SignUpInput) (*cognitoidentityprovider.SignUpOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.SignUpOutput{UserSub: aws.String("a1b2c3d4-5678-90ab-cdef-TEST11111")}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","password":"superSecretPassword123!"}`,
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
