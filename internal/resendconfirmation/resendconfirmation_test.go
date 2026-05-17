package resendconfirmation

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
	resendconfirmationtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/resendconfirmation/types"
)

// mockCognito is a hand-written test double satisfying
// cognitoResendConfirmationCodeAPI. ResendConfirmationCodeFn lets each
// test case decide what the SDK call returns.
type mockCognito struct {
	ResendConfirmationCodeFn func(ctx context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error)
}

func (m *mockCognito) ResendConfirmationCode(ctx context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
	return m.ResendConfirmationCodeFn(ctx, in)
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
// ResendConfirmationCodeOutput in the body. Verify the SDK call received
// ClientID, email as Username, and a non-empty SECRET_HASH.
func TestNewHandler_Success(t *testing.T) {
	// newHandlerWithMock builds Options with ClientSecret = "" (zero
	// value), so the handler's SECRET_HASH is computed against an empty
	// secret. cognitosecret.Hash itself is pinned against an
	// openssl-derived vector in internal/cognitosecret/secret_test.go —
	// chaining off it here proves the handler reaches that helper with
	// the right inputs without re-testing the underlying crypto.
	wantHash := cognitosecret.Hash("user@example.com", "5lb8cms2a7di4fntltest11111", "")

	mock := &mockCognito{
		ResendConfirmationCodeFn: func(ctx context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Username), "user@example.com"; got != want {
				t.Errorf("Username = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.SecretHash), wantHash; got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ResendConfirmationCodeOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email": "user@example.com"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out resendconfirmationtypes.ResendConfirmationCodeOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL (no email field), INVALID_EMAIL (bad format). Each case
// must return 400 with the matching ErrorCode and must NOT invoke the
// mock's ResendConfirmationCode.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: resendconfirmationtypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing email",
			body:     `{}`,
			wantCode: resendconfirmationtypes.ErrorCodeMissingEmail,
		},
		{
			name:     "invalid email",
			body:     `{"email": "not-an-email"}`,
			wantCode: resendconfirmationtypes.ErrorCodeInvalidEmail,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ResendConfirmationCodeFn: func(ctx context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
					t.Fatalf("ResendConfirmationCode should not be called when validation fails body %s", tc.body)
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
// to the expected ErrorCode + HTTP status. Covers
// NotAuthorizedException and UserNotFoundException → ALREADY_CONFIRMED
// (409), CodeDeliveryFailureException → CODE_DELIVERY_FAILURE (502),
// LimitExceededException and TooManyRequestsException → RATE_LIMITED
// (429), InvalidParameterException → INVALID_PARAMETER (400), unknown
// error → INTERNAL_ERROR (500), context.DeadlineExceeded → TIMEOUT
// (504).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email": "user@example.com"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantMsg    string
		wantStatus int
	}{
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   resendconfirmationtypes.ErrorCodeAlreadyConfirmed,
			wantStatus: 409,
		},
		{
			name:       "user not found",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   resendconfirmationtypes.ErrorCodeAlreadyConfirmed,
			wantStatus: 409,
		},
		{
			name:       "code delivery failure",
			sdkError:   &cognitoidptypes.CodeDeliveryFailureException{},
			wantCode:   resendconfirmationtypes.ErrorCodeCodeDeliveryFailure,
			wantStatus: 502,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   resendconfirmationtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   resendconfirmationtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   resendconfirmationtypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   resendconfirmationtypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   resendconfirmationtypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ResendConfirmationCodeFn: func(ctx context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/resend-confirmation"})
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

// TestNewHandler_SendsSecretHash proves the ResendConfirmationCode call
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
		body     = `{"email":"user@example.com"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		ResendConfirmationCodeFn: func(_ context.Context, in *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
			if got := aws.ToString(in.SecretHash); got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ResendConfirmationCodeOutput{}, nil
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
// kills the function. Verified by capturing the deadline observed by
// the SDK mock and comparing it to parentDeadline - responseHeadroom.
func TestNewHandler_AppliesResponseHeadroom(t *testing.T) {
	parentDeadline := time.Now().Add(5 * time.Second)

	var (
		observedDeadline time.Time
		observedOk       bool
	)
	mock := &mockCognito{
		ResendConfirmationCodeFn: func(ctx context.Context, _ *cognitoidentityprovider.ResendConfirmationCodeInput) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.ResendConfirmationCodeOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com"}`,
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
