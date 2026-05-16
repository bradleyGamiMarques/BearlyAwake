package autosignin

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
	autosignintypes "github.com/bradleyGamiMarques/BearlyAwake/internal/autosignin/types"
	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
)

// mockCognito is a hand-written test double satisfying
// cognitoAutoSignInAPI. AdminInitiateAuthFn lets each test case decide
// what the SDK call returns.
type mockCognito struct {
	AdminInitiateAuthFn func(ctx context.Context, in *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error)
}

func (m *mockCognito) AdminInitiateAuth(ctx context.Context, in *cognitoidentityprovider.AdminInitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
	return m.AdminInitiateAuthFn(ctx, in)
}

// newHandlerWithMock wires a mockCognito into Options and returns the
// Lambda Handler under test.
func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:    m,
		UserPoolID: "us-east-1_TESTPOOL1",
		ClientID:   "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns
// AuthenticationResult → 200 with tokens in the response body. Asserts
// the SDK call received UserPoolID, ClientID, AuthFlow=USER_AUTH,
// Session top-level, USERNAME in AuthParameters.
func TestNewHandler_Success(t *testing.T) {
	const sessionToken = "test-signup-session-abcdefghij"
	mock := &mockCognito{
		AdminInitiateAuthFn: func(_ context.Context, in *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
			if got, want := aws.ToString(in.UserPoolId), "us-east-1_TESTPOOL1"; got != want {
				t.Errorf("UserPoolId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := in.AuthFlow, cognitoidptypes.AuthFlowTypeUserAuth; got != want {
				t.Errorf("AuthFlow = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Session), sessionToken; got != want {
				t.Errorf("Session = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["USERNAME"], "user@example.com"; got != want {
				t.Errorf("USERNAME = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.AdminInitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken:  aws.String("test-access-token"),
					IdToken:      aws.String("test-id-token"),
					RefreshToken: aws.String("test-refresh-token"),
					ExpiresIn:    3600,
					TokenType:    aws.String("Bearer"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","session":"test-signup-session-abcdefghij"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}

	var out autosignintypes.AutoSignInOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if out.AuthenticationResult == nil {
		t.Fatalf("AuthenticationResult = nil, want non-nil")
	}
	if got, want := aws.ToString(out.AuthenticationResult.AccessToken), "test-access-token"; got != want {
		t.Errorf("AccessToken = %q, want %q", got, want)
	}
	if got, want := aws.ToString(out.AuthenticationResult.IdToken), "test-id-token"; got != want {
		t.Errorf("IdToken = %q, want %q", got, want)
	}
	if got, want := aws.ToString(out.AuthenticationResult.RefreshToken), "test-refresh-token"; got != want {
		t.Errorf("RefreshToken = %q, want %q", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed
// JSON), MISSING_EMAIL, INVALID_EMAIL, and MISSING_SESSION for both
// the absent-field and empty-string cases. Each case must return 400
// with the matching ErrorCode and must NOT invoke the mock's
// AdminInitiateAuth.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{name: "invalid body", body: `{not json`, wantCode: autosignintypes.ErrorCodeInvalidBody},
		{name: "missing email", body: `{"session":"test-signup-session-abcdefghij"}`, wantCode: autosignintypes.ErrorCodeMissingEmail},
		{name: "invalid email", body: `{"email":"not-an-email","session":"test-signup-session-abcdefghij"}`, wantCode: autosignintypes.ErrorCodeInvalidEmail},
		{name: "missing session", body: `{"email":"user@example.com"}`, wantCode: autosignintypes.ErrorCodeMissingSession},
		{name: "empty session", body: `{"email":"user@example.com","session":""}`, wantCode: autosignintypes.ErrorCodeMissingSession},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				AdminInitiateAuthFn: func(context.Context, *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
					t.Fatalf("AdminInitiateAuth should not be called when validation fails body %s", tc.body)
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
				t.Errorf("StatusCode = %d, want %d body %s", got, want, resp.Body)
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

// TestNewHandler_SendsSecretHash proves the AdminInitiateAuth call
// carries SECRET_HASH = base64(HMAC-SHA256(clientSecret, username +
// clientID)) inside AuthParameters. Recomputing the expected hash via
// cognitosecret.Hash chains off the test vector pinned in
// internal/cognitosecret/secret_test.go.
func TestNewHandler_SendsSecretHash(t *testing.T) {
	const (
		clientID = "5lb8cms2a7di4fntltest11111"
		email    = "user@example.com"
		secret   = "swordfish"
		body     = `{"email":"user@example.com","session":"test-signup-session-abcdefghij"}`
	)
	want := cognitosecret.Hash(email, clientID, secret)

	mock := &mockCognito{
		AdminInitiateAuthFn: func(_ context.Context, in *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
			if got := in.AuthParameters["SECRET_HASH"]; got != want {
				t.Errorf("SECRET_HASH = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.AdminInitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken: aws.String("test-access-token"),
				},
			}, nil
		},
	}

	h := NewHandler(Options{
		Cognito:      mock,
		UserPoolID:   "us-east-1_TESTPOOL1",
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

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps
// to the expected ErrorCode + HTTP status. NotAuthorized signals a
// stale/invalid session; UnsupportedOperation flags a misconfigured
// app client (USER_AUTH not in explicit_auth_flows).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"email":"user@example.com","session":"test-signup-session-abcdefghij"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   autosignintypes.ErrorCodeInvalidSession,
			wantStatus: 401,
		},
		{
			name:       "unsupported operation",
			sdkError:   &cognitoidptypes.UnsupportedOperationException{},
			wantCode:   autosignintypes.ErrorCodeUnsupportedFlow,
			wantStatus: 400,
		},
		{
			name:       "limit exceeded",
			sdkError:   &cognitoidptypes.LimitExceededException{},
			wantCode:   autosignintypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   autosignintypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   autosignintypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   autosignintypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   autosignintypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				AdminInitiateAuthFn: func(context.Context, *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/auto-sign-in"})
			if err != nil {
				t.Errorf("handler returned error %v", err)
				return
			}
			if got, want := resp.StatusCode, tc.wantStatus; got != want {
				t.Errorf("StatusCode = %d, want %d body %s", got, want, resp.Body)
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

// TestNewHandler_ChallengePassthrough: when Cognito returns a
// ChallengeName (e.g. SOFTWARE_TOKEN_MFA because the user has TOTP
// MFA enrolled), the handler must return 200 with the challenge
// fields populated and no AuthenticationResult. The frontend
// surfaces "MFA not supported" in that branch until MFA UI ships;
// this isn't an SDK error so it belongs alongside the happy path.
func TestNewHandler_ChallengePassthrough(t *testing.T) {
	mock := &mockCognito{
		AdminInitiateAuthFn: func(context.Context, *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
			return &cognitoidentityprovider.AdminInitiateAuthOutput{
				ChallengeName:       cognitoidptypes.ChallengeNameTypeSoftwareTokenMfa,
				Session:             aws.String("challenge-session-handle-1234567890"),
				ChallengeParameters: map[string]string{"USER_ID_FOR_SRP": "user@example.com"},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","session":"test-signup-session-abcdefghij"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d body %s", got, want, resp.Body)
	}

	var out autosignintypes.AutoSignInOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if got, want := out.ChallengeName, cognitoidptypes.ChallengeNameTypeSoftwareTokenMfa; got != want {
		t.Errorf("ChallengeName = %q, want %q", got, want)
	}
	if got, want := aws.ToString(out.Session), "challenge-session-handle-1234567890"; got != want {
		t.Errorf("Session = %q, want %q", got, want)
	}
	if out.AuthenticationResult != nil {
		t.Errorf("AuthenticationResult = %+v, want nil for challenge response", out.AuthenticationResult)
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
		AdminInitiateAuthFn: func(ctx context.Context, _ *cognitoidentityprovider.AdminInitiateAuthInput) (*cognitoidentityprovider.AdminInitiateAuthOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.AdminInitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken: aws.String("test-access-token"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"email":"user@example.com","session":"test-signup-session-abcdefghij"}`,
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
