package signout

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
	signouttypes "github.com/bradleyGamiMarques/BearlyAwake/internal/signout/types"
)

// mockCognito is a hand-written test double satisfying cognitoSignOutAPI.
// SignOutFn lets each test case decide what the SDK call returns. The
// field is named after the package's operation rather than the SDK
// method (RevokeToken) so test setup reads as the route under test.
type mockCognito struct {
	SignOutFn func(ctx context.Context, in *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error)
}

func (m *mockCognito) RevokeToken(ctx context.Context, in *cognitoidentityprovider.RevokeTokenInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.RevokeTokenOutput, error) {
	return m.SignOutFn(ctx, in)
}

func newHandlerWithMock(m *mockCognito, secret string) Handler {
	return NewHandler(Options{
		Cognito:      m,
		ClientID:     "5lb8cms2a7di4fntltest11111",
		ClientSecret: secret,
	})
}

// TestNewHandler_Success: valid body + Cognito returns OK → 200 with
// empty SignOutOutput. Verify the SDK call received ClientID, the
// refresh_token from the body as Token, and ClientSecret verbatim
// (NOT a hash) per the per-route option [[feedback_mock_field_naming]]
// pattern.
func TestNewHandler_Success(t *testing.T) {
	const secret = "swordfish"

	mock := &mockCognito{
		SignOutFn: func(_ context.Context, in *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error) {
			if got, want := aws.ToString(in.ClientId), "5lb8cms2a7di4fntltest11111"; got != want {
				t.Errorf("ClientId = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.Token), "refresh-token-redacted"; got != want {
				t.Errorf("Token = %q, want %q", got, want)
			}
			if got, want := aws.ToString(in.ClientSecret), secret; got != want {
				t.Errorf("ClientSecret = %q, want %q", got, want)
			}
			return &cognitoidentityprovider.RevokeTokenOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock, secret)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted"}`,
	})
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	if got, want := resp.StatusCode, 200; got != want {
		t.Fatalf("StatusCode = %d, want %d, body %s", got, want, resp.Body)
	}
	var out signouttypes.SignOutOutput
	if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
		t.Fatalf("decode body %v", err)
	}
}

// TestNewHandler_ValidationErrors: covers INVALID_BODY (malformed
// JSON), MISSING_REFRESH_TOKEN (absent or empty). Each case must
// return 400 with the matching ErrorCode and must NOT invoke the
// mock's RevokeToken.
func TestNewHandler_ValidationErrors(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode autherr.Code
	}{
		{
			name:     "invalid body",
			body:     `{not json`,
			wantCode: signouttypes.ErrorCodeInvalidBody,
		},
		{
			name:     "missing refresh_token field",
			body:     `{}`,
			wantCode: signouttypes.ErrorCodeMissingRefreshToken,
		},
		{
			name:     "empty refresh_token",
			body:     `{"refresh_token":""}`,
			wantCode: signouttypes.ErrorCodeMissingRefreshToken,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignOutFn: func(_ context.Context, _ *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error) {
					t.Fatalf("RevokeToken should not be called when validation fails body %s", tc.body)
					return nil, nil
				},
			}
			h := newHandlerWithMock(mock, "swordfish")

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
// to the expected ErrorCode + HTTP status. NotAuthorized →
// INVALID_TOKEN (401, wrong client secret OR already-revoked token).
// UnsupportedTokenType → INVALID_TOKEN (400, caller sent an access or
// id token). TooManyRequests → RATE_LIMITED (429). InvalidParameter →
// INVALID_PARAMETER (400). Unknown → INTERNAL_ERROR (500).
// context.DeadlineExceeded → TIMEOUT (504).
func TestNewHandler_CognitoErrorMapping(t *testing.T) {
	const body = `{"refresh_token":"refresh-token-redacted"}`
	cases := []struct {
		name       string
		sdkError   error
		wantCode   autherr.Code
		wantStatus int
	}{
		{
			name:       "not authorized",
			sdkError:   &cognitoidptypes.NotAuthorizedException{},
			wantCode:   signouttypes.ErrorCodeInvalidToken,
			wantStatus: 401,
		},
		{
			name:       "unsupported token type",
			sdkError:   &cognitoidptypes.UnsupportedTokenTypeException{},
			wantCode:   signouttypes.ErrorCodeInvalidToken,
			wantStatus: 400,
		},
		{
			name:       "too many requests",
			sdkError:   &cognitoidptypes.TooManyRequestsException{},
			wantCode:   signouttypes.ErrorCodeRateLimited,
			wantStatus: 429,
		},
		{
			name:       "invalid parameter",
			sdkError:   &cognitoidptypes.InvalidParameterException{},
			wantCode:   signouttypes.ErrorCodeInvalidParameter,
			wantStatus: 400,
		},
		{
			name:       "unknown error maps to internal error",
			sdkError:   errors.New("connection reset by peer"),
			wantCode:   signouttypes.ErrorCodeInternalError,
			wantStatus: 500,
		},
		{
			name:       "context deadline exceeded maps to timeout",
			sdkError:   context.DeadlineExceeded,
			wantCode:   signouttypes.ErrorCodeTimeout,
			wantStatus: 504,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCognito{
				SignOutFn: func(_ context.Context, _ *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error) {
					return nil, tc.sdkError
				},
			}
			h := newHandlerWithMock(mock, "swordfish")

			resp, err := h(context.Background(), events.APIGatewayProxyRequest{Body: body, Resource: "/auth/sign-out"})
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

// TestNewHandler_SendsClientSecretVerbatim is the key shape assertion
// for sign-out: RevokeToken on a confidential app client takes the
// raw ClientSecret as a direct field, NOT a SECRET_HASH derived from
// it. This is the one credentialed Cognito API that diverges from the
// SECRET_HASH pattern every sibling Lambda uses.
func TestNewHandler_SendsClientSecretVerbatim(t *testing.T) {
	const secret = "this-is-the-raw-secret-not-a-hash"

	mock := &mockCognito{
		SignOutFn: func(_ context.Context, in *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error) {
			if got, want := aws.ToString(in.ClientSecret), secret; got != want {
				t.Errorf("ClientSecret = %q, want %q (raw, not hashed)", got, want)
			}
			return &cognitoidentityprovider.RevokeTokenOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock, secret)

	resp, err := h(context.Background(), events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted"}`,
	})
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
		SignOutFn: func(ctx context.Context, _ *cognitoidentityprovider.RevokeTokenInput) (*cognitoidentityprovider.RevokeTokenOutput, error) {
			observedDeadline, observedOk = ctx.Deadline()
			return &cognitoidentityprovider.RevokeTokenOutput{}, nil
		},
	}
	h := newHandlerWithMock(mock, "swordfish")

	ctx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()

	if _, err := h(ctx, events.APIGatewayProxyRequest{
		Body: `{"refresh_token":"refresh-token-redacted"}`,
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
