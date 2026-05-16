package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/bradleyGamiMarques/BearlyAwake/internal/cognitosecret"
)

// cognitoAPI is the narrow surface of the Cognito SDK that this package
// actually calls. Defining it here (rather than using the concrete
// *cognitoidentityprovider.Client) lets tests substitute a fake without
// pulling in the rest of the SDK. *cognitoidentityprovider.Client
// satisfies this interface automatically via Go's structural typing.
type cognitoAPI interface {
	SignUp(ctx context.Context, params *cognitoidentityprovider.SignUpInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.SignUpOutput, error)
	ConfirmSignUp(ctx context.Context, params *cognitoidentityprovider.ConfirmSignUpInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmSignUpOutput, error)
	ResendConfirmationCode(ctx context.Context, params *cognitoidentityprovider.ResendConfirmationCodeInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ResendConfirmationCodeOutput, error)
	AdminInitiateAuth(ctx context.Context, params *cognitoidentityprovider.AdminInitiateAuthInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminInitiateAuthOutput, error)
	ForgotPassword(ctx context.Context, params *cognitoidentityprovider.ForgotPasswordInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ForgotPasswordOutput, error)
	ConfirmForgotPassword(ctx context.Context, params *cognitoidentityprovider.ConfirmForgotPasswordInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmForgotPasswordOutput, error)
	RevokeToken(ctx context.Context, params *cognitoidentityprovider.RevokeTokenInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.RevokeTokenOutput, error)
}

// Deps bundles the runtime dependencies the handlers need. Constructed once
// at Lambda cold-start (from main → LoadDeps) and reused across every
// invocation via the closure NewHandler returns. The hot path never re-reads
// env vars or rebuilds the AWS config.
//
// USER_POOL_ID and CLIENT_ID are non-secret identifiers; reading them
// from Lambda env vars is fine. ClientSecret, when populated, is the
// confidential app-client secret fetched from Secrets Manager at
// cold-start via CLIENT_SECRET_ARN. While that env var is unset (the
// rollout window before generate_secret flips on the user pool client),
// ClientSecret stays empty and the handlers do not send SECRET_HASH —
// matching the public-client wire format.
type Deps struct {
	Cognito      cognitoAPI
	UserPoolID   string
	ClientID     string
	ClientSecret string
}

// LoadDeps runs once at Lambda init. Each required env var is read through
// requiredEnv so we get a clear per-variable error message if one is missing.
// CLIENT_SECRET_ARN is intentionally optional during the SECRET_HASH
// rollout: when set, the secret is fetched from Secrets Manager and
// every Cognito call sends SECRET_HASH; when unset, the Lambda runs in
// public-client mode. A follow-up PR will make CLIENT_SECRET_ARN
// required once the Cognito app client is confidential.
func LoadDeps(ctx context.Context) (Deps, error) {
	poolID, err := requiredEnv("USER_POOL_ID")
	if err != nil {
		return Deps{}, err
	}
	clientID, err := requiredEnv("CLIENT_ID")
	if err != nil {
		return Deps{}, err
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return Deps{}, fmt.Errorf("load aws config: %w", err)
	}

	deps := Deps{
		Cognito:    cognitoidentityprovider.NewFromConfig(cfg),
		UserPoolID: poolID,
		ClientID:   clientID,
	}

	if secretARN := strings.TrimSpace(os.Getenv("CLIENT_SECRET_ARN")); secretARN != "" {
		secret, err := cognitosecret.Fetch(ctx, secretsmanager.NewFromConfig(cfg), secretARN)
		if err != nil {
			return Deps{}, err
		}
		deps.ClientSecret = secret
	}

	return deps, nil
}

// secretHash returns the SECRET_HASH pointer Cognito expects on every
// credentialed call, or nil when no client secret is loaded. The nil
// result is load-bearing: a public client must omit the field entirely,
// not send an empty pointer, or Cognito rejects the call.
func (d Deps) secretHash(username string) *string {
	if d.ClientSecret == "" {
		return nil
	}
	h := cognitosecret.Hash(username, d.ClientID, d.ClientSecret)
	return &h
}

// addSecretHash inserts SECRET_HASH into an AdminInitiateAuth
// AuthParameters map when a client secret is loaded. The map-shaped
// SECRET_HASH lives alongside USERNAME/PASSWORD/REFRESH_TOKEN rather
// than as a top-level field because AdminInitiateAuth funnels every
// flow's parameters through the same string→string map.
func (d Deps) addSecretHash(authParams map[string]string, username string) {
	if d.ClientSecret == "" {
		return
	}
	authParams["SECRET_HASH"] = cognitosecret.Hash(username, d.ClientID, d.ClientSecret)
}

// requiredEnv reads an env var that must be set, trimming whitespace and
// returning a clear error naming the missing variable.
func requiredEnv(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s env var is required", name)
	}
	return value, nil
}
