package resetpassword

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
	resetpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resetpassword/types"
)

// mockCognito is a hand-written test double satisfying
// cognitoResetPasswordAPI. ResetPasswordFn lets each test case decide
// what the SDK call returns. The field is named after the package's
// operation rather than the SDK method (ConfirmForgotPassword) so test
// setup reads as the route under test.
type mockCognito struct {
	ResetPasswordFn func(ctx context.Context, in *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error)
}

func (m *mockCognito) ConfirmForgotPassword(ctx context.Context, in *cognitoidentityprovider.ConfirmForgotPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
	return m.ResetPasswordFn(ctx, in)
}

func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:  m,
		ClientID: "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with
// empty ResetPasswordOutput. Verify the SDK call received ClientID,
// Username, ConfirmationCode, Password, and a non-empty SECRET_HASH.
func TestNewHandler_Success(t *testing.T) {
	wantHash := cognitosecret.Hash("user@example.com", "5lb8cms2a7di4fntltest11111", "")

	mock := &mockCognito{
		ResetPasswordFn: func(_ context.Context, in *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Username), "user@example.com"; got != want {
				t.Errorf("Username = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.ConfirmationCode), "123456"; got != want {
				t.Errorf("ConfirmationCode = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Password), "n3wP@ssw0rd"; got != want {
				t.Errorf("Password = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.SecretHash), wantHash; got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ConfirmForgotPasswordOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","code":"123456","new_password":"n3wP@ssw0rd"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out resetpasswordtypes.ResetPasswordOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL, INVALID_EMAIL, MISSING_CODE (absent or empty),
// MISSING_NEW_PASSWORD (absent or empty). Each case must return 400
// with the matching ErrorCode and must NOT invoke the mock's
// ConfirmForgotPassword.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: resetpasswordtypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing email",
			body:     `{"code":"123456","new_password":"n3wP@ssw0rd"}`,
			wantCode: resetpasswordtypes.ErrorCodeMissingEmail,
		},
		{
			name:     "invalid email",
			body:     `{"email":"not-an-email","code":"123456","new_password":"n3wP@ssw0rd"}`,
			wantCode: resetpasswordtypes.ErrorCodeInvalidEmail,
		},
		{
			name:     "missing code field",
			body:     `{"email":"user@example.com","new_password":"n3wP@ssw0rd"}`,
			wantCode: resetpasswordtypes.ErrorCodeMissingCode,
		},
		{
			name:     "empty code",
			body:     `{"email":"user@example.com","code":"","new_password":"n3wP@ssw0rd"}`,
			wantCode: resetpasswordtypes.ErrorCodeMissingCode,
		},
		{
			name:     "missing new_password field",
			body:     `{"email":"user@example.com","code":"123456"}`,
			wantCode: resetpasswordtypes.ErrorCodeMissingNewPassword,
		},
		{
			name:     "empty new_password",
			body:     `{"email":"user@example.com","code":"123456","new_password":""}`,
			wantCode: resetpasswordtypes.ErrorCodeMissingNewPassword,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ResetPasswordFn: func(_ context.Context, _ *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
					t.Fatalf("ConfirmForgotPassword should not be called when validation fails body %s", tc.body)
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

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps
// to the expected ErrorCode + HTTP status. CodeMismatch → INVALID_CODE,
// ExpiredCode → EXPIRED_CODE, InvalidPassword → INVALID_PASSWORD,
// NotAuthorized / UserNotFound → INVALID_CODE (collapsed),
// LimitExceeded / TooManyRequests / TooManyFailedAttempts → RATE_LIMITED,
// InvalidParameter → INVALID_PARAMETER, unknown → INTERNAL_ERROR,
// context.DeadlineExceeded → TIMEOUT.
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email":"user@example.com","code":"123456","new_password":"n3wP@ssw0rd"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "code mismatch",
			sdkError:   &cognitoidptypes.CodeMismatchException{},
			wantCode:   resetpasswordtypes.ErrorCodeInvalidCode,
			wantStatus: 400,
		},
		{
			name:       "expired code",
			sdkError:   &cognitoidptypes.ExpiredCodeException{},
			wantCode:   resetpasswordtypes.ErrorCodeExpiredCode,
			wantStatus: 400,
		},
		{
			name:       "invalid password",
			sdkError:   &cognitoidptypes.InvalidPasswordException{},
			wantCode:   resetpasswordtypes.ErrorCodeInvalidPassword,
			wantStatus: 400,
		},
		{
			name:       "not authorized folds to invalid code",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   resetpasswordtypes.ErrorCodeInvalidCode,
			wantStatus: 400,
		},
		{
			name:       "user not found folds to invalid code",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   resetpasswordtypes.ErrorCodeInvalidCode,
			wantStatus: 400,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   resetpasswordtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   resetpasswordtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many failed attempts",
			sdkError:   &cognitoidptypes.TooManyFailedAttemptsException{},
			wantCode:   resetpasswordtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   resetpasswordtypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   resetpasswordtypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   resetpasswordtypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ResetPasswordFn: func(_ context.Context, _ *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/reset-password"})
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

// TestNewHandler_SendsSecretHash proves the ConfirmForgotPassword call
// carries the SECRET_HASH Cognito requires from a confidential app
// client: base64(HMAC-SHA256(clientSecret, username + clientID)). Pin
// against cognitosecret.Hash so this test chains off
// internal/cognitosecret/secret_test.go without duplicating its
// openssl-derived vector.
func TestNewHandler_SendsSecretHash(t *testing.T) {
	const (
		clientID = "5lb8cms2a7di4fntltest11111"
		email    = "user@example.com"
		secret   = "swordfish"
		body     = `{"email":"user@example.com","code":"123456","new_password":"n3wP@ssw0rd"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		ResetPasswordFn: func(_ context.Context, in *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
			if got := aws.ToString(in.SecretHash); got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ConfirmForgotPasswordOutput{}, nil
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
// kills the function.
func TestNewHandler_AppliesResponseHeadroom(t *testing.T) {
	parentDeadline := time.Now().Add(5 * time.Second)

	var (
		observedDeadline time.Time
		observedOk       bool
	)
	mock := &mockCognito{
		ResetPasswordFn: func(ctx context.Context, _ *cognitoidentityprovider.ConfirmForgotPasswordInput) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.ConfirmForgotPasswordOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","code":"123456","new_password":"n3wP@ssw0rd"}`,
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
