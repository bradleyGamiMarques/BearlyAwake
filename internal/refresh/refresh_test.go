package refresh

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
	refreshtypes "github.com/bradleyGamiMarques/BearlyAwake/internal/refresh/types"
)

// mockCognito is a hand-written test double satisfying cognitoRefreshAPI.
// RefreshFn lets each test case decide what the SDK call returns. The
// field is named after the package's operation rather than the SDK
// method (InitiateAuth) so test setup reads as the route under test.
type mockCognito struct {
	RefreshFn func(ctx context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error)
}

func (m *mockCognito) InitiateAuth(ctx context.Context, in *cognitoidentityprovider.InitiateAuthInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.InitiateAuthOutput, error) {
	return m.RefreshFn(ctx, in)
}

func newHandlerWithMock(m *mockCognito) Handler {
	return NewHandler(Options{
		Cognito:  m,
		ClientID: "5lb8cms2a7di4fntltest11111",
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with
// RefreshOutput in the body. Verify the SDK call received ClientID,
// the REFRESH_TOKEN_AUTH flow, REFRESH_TOKEN + USERNAME in
// AuthParameters, and a non-empty SECRET_HASH keyed off USERNAME.
func TestNewHandler_Success(t *testing.T) {
	wantHash := cognitosecret.Hash("user@example.com", "5lb8cms2a7di4fntltest11111", "")

	mock := &mockCognito{
		RefreshFn: func(_ context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := in.AuthFlow, cognitoidptypes.AuthFlowTypeRefreshTokenAuth; got != want {
				t.Errorf("AuthFlow = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["REFRESH_TOKEN"], "refresh-token-redacted"; got != want {
				t.Errorf("AuthParameters[REFRESH_TOKEN] = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["USERNAME"], "user@example.com"; got != want {
				t.Errorf("AuthParameters[USERNAME] = %q, want %q", got, want)
			}
			if got, want := in.AuthParameters["SECRET_HASH"], wantHash; got != want {
				t.Errorf("AuthParameters[SECRET_HASH] = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.InitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken: aws.String("new-access-token"),
					IdToken:     aws.String("new-id-token"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted","username":"user@example.com"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out refreshtypes.RefreshOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
	if out.AuthenticationResult == nil {
		t.Fatalf("AuthenticationResult is nil, want non-nil")
	}
	if got, want := aws.ToString(out.AuthenticationResult.AccessToken), "new-access-token"; got != want {
		t.Errorf("AccessToken = %q, want %q", got, want)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed
// JSON), MISSING_REFRESH_TOKEN (absent or empty), MISSING_USERNAME
// (absent or empty). Each case must return 400 with the matching
// ErrorCode and must NOT invoke the mock's InitiateAuth.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: refreshtypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing refresh_token field",
			body:     `{"username":"user@example.com"}`,
			wantCode: refreshtypes.ErrorCodeMissingRefreshToken,
		},
		{
			name:     "empty refresh_token",
			body:     `{"refresh_token":"","username":"user@example.com"}`,
			wantCode: refreshtypes.ErrorCodeMissingRefreshToken,
		},
		{
			name:     "missing username field",
			body:     `{"refresh_token":"refresh-token-redacted"}`,
			wantCode: refreshtypes.ErrorCodeMissingUsername,
		},
		{
			name:     "empty username",
			body:     `{"refresh_token":"refresh-token-redacted","username":""}`,
			wantCode: refreshtypes.ErrorCodeMissingUsername,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				RefreshFn: func(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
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

// TestNewHandler_CognitoErrorMapping: each Cognito SDK exception maps
// to the expected ErrorCode + HTTP status. NotAuthorized and
// UserNotFound both collapse to INVALID_REFRESH_TOKEN (401).
// TooManyRequests → RATE_LIMITED (429). InvalidParameter →
// INVALID_PARAMETER (400). Unknown → INTERNAL_ERROR (500).
// context.DeadlineExceeded → TIMEOUT (504).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"refresh_token":"refresh-token-redacted","username":"user@example.com"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   refreshtypes.ErrorCodeInvalidRefreshToken,
			wantStatus: 401,
		},
		{
			name:       "user not found folds to invalid refresh token",
			sdkError:   &cognitoidptypes.UserNotFoundException{},
			wantCode:   refreshtypes.ErrorCodeInvalidRefreshToken,
			wantStatus: 401,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   refreshtypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   refreshtypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   refreshtypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   refreshtypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				RefreshFn: func(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock)

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/refresh"})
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

// TestNewHandler_RefreshFailedWhenAuthenticationResultNil: a non-error
// InitiateAuth response with no AuthenticationResult (Cognito returned
// a challenge instead of tokens) must surface as 401 REFRESH_FAILED
// rather than 200 with a zero-valued token bundle.
func TestNewHandler_RefreshFailedWhenAuthenticationResultNil(t *testing.T) {
	mock := &mockCognito{
		RefreshFn: func(_ context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			return &cognitoidentityprovider.InitiateAuthOutput{
				ChallengeName: cognitoidptypes.ChallengeNameTypeMfaSetup,
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted","username":"user@example.com"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 401; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var envelope autherr.ErrorResponse
	if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
		t.Fatalf("json.Unmarshal(resp.Body) = %v body %s", err, resp.Body)
	}
	if got, want := envelope.Error.Code, refreshtypes.ErrorCodeRefreshFailed; got != want {
		t.Errorf("error.Code = %q, want %q", got, want)
	}
}

// TestNewHandler_SendsSecretHash proves the InitiateAuth call carries
// the SECRET_HASH Cognito requires from a confidential app client:
// base64(HMAC-SHA256(clientSecret, username + clientID)). For
// REFRESH_TOKEN_AUTH the hash is keyed off USERNAME (the original
// account identifier), NOT the refresh token. Pin against
// cognitosecret.Hash so this test chains off
// internal/cognitosecret/secret_test.go without duplicating its
// openssl-derived vector.
func TestNewHandler_SendsSecretHash(t *testing.T) {
	const (
		clientID = "5lb8cms2a7di4fntltest11111"
		username = "user@example.com"
		secret   = "swordfish"
		body     = `{"refresh_token":"refresh-token-redacted","username":"user@example.com"}`
	)
	want := cognitosecret.Hash(username, clientID, secret)

	mock := &mockCognito{
		RefreshFn: func(_ context.Context, in *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			if got := in.AuthParameters["SECRET_HASH"]; got != want {
				t.Errorf("AuthParameters[SECRET_HASH] = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.InitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken: aws.String("new-access-token"),
				},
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
		RefreshFn: func(ctx context.Context, _ *cognitoidentityprovider.InitiateAuthInput) (*cognitoidentityprovider.InitiateAuthOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.InitiateAuthOutput{
				AuthenticationResult: &cognitoidptypes.AuthenticationResultType{
					AccessToken: aws.String("new-access-token"),
				},
			}, nil
		},
	}
	h := newHandlerWithMock(mock)

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted","username":"user@example.com"}`,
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
