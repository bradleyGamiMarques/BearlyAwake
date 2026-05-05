package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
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
// USER_POOL_ID and CLIENT_ID are non-secret identifiers (the app client has
// generate_secret=false), so reading them from Lambda env vars is fine —
// no SSM/Secrets Manager indirection. If we ever add a confidential client
// secret or other actual secrets, those should go in Secrets Manager.
type Deps struct {
	Cognito    cognitoAPI
	UserPoolID string
	ClientID   string
}

// LoadDeps runs once at Lambda init. Each required env var is read through
// requiredEnv so we get a clear per-variable error message if one is missing.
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

	return Deps{
		Cognito:    cognitoidentityprovider.NewFromConfig(cfg),
		UserPoolID: poolID,
		ClientID:   clientID,
	}, nil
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
