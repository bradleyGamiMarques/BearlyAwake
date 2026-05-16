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
// from Lambda env vars is fine. ClientSecret is the confidential
// app-client secret fetched from Secrets Manager at cold-start via
// CLIENT_SECRET_ARN — the app client is permanently confidential, so
// the field is always populated and every credentialed Cognito call
// sends SECRET_HASH.
type Deps struct {
	Cognito      cognitoAPI
	UserPoolID   string
	ClientID     string
	ClientSecret string
}

// LoadDeps runs once at Lambda init. Each required env var is read
// through requiredEnv so we get a clear per-variable error message if
// one is missing. CLIENT_SECRET_ARN is required: the app client is
// confidential, and a Lambda that started without it would fail every
// Cognito call with "Unable to verify secret hash for client …".
// Fail loudly at cold-start instead.
func LoadDeps(ctx context.Context) (Deps, error) {
	poolID, err := requiredEnv("USER_POOL_ID")
	if err != nil {
		return Deps{}, err
	}
	clientID, err := requiredEnv("CLIENT_ID")
	if err != nil {
		return Deps{}, err
	}
	secretARN, err := requiredEnv("CLIENT_SECRET_ARN")
	if err != nil {
		return Deps{}, err
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return Deps{}, fmt.Errorf("load aws config: %w", err)
	}

	secret, err := cognitosecret.Fetch(ctx, secretsmanager.NewFromConfig(cfg), secretARN)
	if err != nil {
		return Deps{}, err
	}

	return Deps{
		Cognito:      cognitoidentityprovider.NewFromConfig(cfg),
		UserPoolID:   poolID,
		ClientID:     clientID,
		ClientSecret: secret,
	}, nil
}

// secretHash returns the SECRET_HASH pointer Cognito expects on every
// credentialed call.
func (d Deps) secretHash(username string) *string {
	h := cognitosecret.Hash(username, d.ClientID, d.ClientSecret)
	return &h
}

// addSecretHash inserts SECRET_HASH into an AdminInitiateAuth
// AuthParameters map. The map-shaped SECRET_HASH lives alongside
// USERNAME/PASSWORD/REFRESH_TOKEN rather than as a top-level field
// because AdminInitiateAuth funnels every flow's parameters through
// the same string→string map.
func (d Deps) addSecretHash(authParams map[string]string, username string) {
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
