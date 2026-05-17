package forgotpassword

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
	forgotpasswordtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/forgotpassword/types"
)

// mockCognito is a hand-written test double satisfying
// cognitoForgotPasswordAPI. ForgotPasswordFn lets each test case
// decide what the SDK call returns. The field is named after the
// package's operation rather than the SDK method so test setup reads
// as the route under test.
type mockCognito struct {
	ForgotPasswordFn func(ctx context.Context, in *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error)
}

func (m *mockCognito) ForgotPassword(ctx context.Context, in *cognitoidentityprovider.ForgotPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
	return m.ForgotPasswordFn(ctx, in)
}

func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:  m,
		ClientID: "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with
// ForgotPasswordOutput in the body. Verify the SDK call received
// ClientID, email as Username, and a non-empty SECRET_HASH.
func TestNewHandler_Success(t *testing.T) {
	wantHash := cognitosecret.Hash("user@example.com", "5lb8cms2a7di4fntltest11111", "")

	mock := &mockCognito{
		ForgotPasswordFn: func(_ context.Context, in *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Username), "user@example.com"; got != want {
				t.Errorf("Username = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.SecretHash), wantHash; got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ForgotPasswordOutput{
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
		Body: `{"email":"user@example.com"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out forgotpasswordtypes.ForgotPasswordOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if out.CodeDeliveryDetails == nil {
		t.Fatalf("CodeDeliveryDetails is nil, want non-nil")
	}
	if got, want := aws.ToString(out.CodeDeliveryDetails.Destination), "u***@example.com"; got != want {
		t.Errorf("Destination = %q, want %q", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed JSON),
// MISSING_EMAIL (no email field), INVALID_EMAIL (bad format). Each case
// must return 400 with the matching ErrorCode and must NOT invoke the
// mock's ForgotPassword.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: forgotpasswordtypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing email",
			body:     `{}`,
			wantCode: forgotpasswordtypes.ErrorCodeMissingEmail,
		},
		{
			name:     "invalid email",
			body:     `{"email":"not-an-email"}`,
			wantCode: forgotpasswordtypes.ErrorCodeInvalidEmail,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ForgotPasswordFn: func(_ context.Context, _ *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
					t.Fatalf("ForgotPassword should not be called when validation fails body %s", tc.body)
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
// to the expected ErrorCode + HTTP status. NotAuthorizedException →
// USER_NOT_CONFIRMED (403, ForgotPassword's specific meaning is "no
// verified delivery medium"). UserNotFoundException maps to
// INTERNAL_ERROR (500) rather than a distinct USER_NOT_FOUND wire code
// — the user pool runs with prevent_user_existence_errors=ENABLED so
// this branch is defensive and must not leak account enumeration.
// CodeDeliveryFailureException → CODE_DELIVERY_FAILURE (502),
// LimitExceededException and TooManyRequestsException → RATE_LIMITED
// (429), InvalidParameterException → INVALID_PARAMETER (400), unknown
// error → INTERNAL_ERROR (500), context.DeadlineExceeded → TIMEOUT
// (504).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email":"user@example.com"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "not authorized maps to user not confirmed",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   forgotpasswordtypes.ErrorCodeUserNotConfirmed,
			wantStatus: 403,
		},
		{
			name:       "user not found folds to internal error",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   forgotpasswordtypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "code delivery failure",
			sdkError:   &cognitoidptypes.CodeDeliveryFailureException{},
			wantCode:   forgotpasswordtypes.ErrorCodeCodeDeliveryFailure,
			wantStatus: 502,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   forgotpasswordtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   forgotpasswordtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   forgotpasswordtypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   forgotpasswordtypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   forgotpasswordtypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				ForgotPasswordFn: func(_ context.Context, _ *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/forgot-password"})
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

// TestNewHandler_SendsSecretHash proves the ForgotPassword call carries
// the SECRET_HASH Cognito requires from a confidential app client:
// base64(HMAC-SHA256(clientSecret, username + clientID)). Pin against
// cognitosecret.Hash so this test chains off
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
		ForgotPasswordFn: func(_ context.Context, in *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
			if got := aws.ToString(in.SecretHash); got != want {
				t.Errorf("SecretHash = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.ForgotPasswordOutput{}, nil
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
		ForgotPasswordFn: func(ctx context.Context, _ *cognitoidentityprovider.ForgotPasswordInput) (*cognitoidentityprovider.ForgotPasswordOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.ForgotPasswordOutput{}, nil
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
