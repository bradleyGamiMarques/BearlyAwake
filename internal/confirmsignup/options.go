package confirmsignup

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

// cognitoConfirmSignUpAPI is the narrow Cognito surface this Lambda
// actually calls. Naming the interface after the operation (rather than
// a generic cognitoAPI) keeps sibling per-route packages —
// internal/signup, internal/signin, etc. — distinguishable when reading
// across them. *cognitoidentityprovider.Client satisfies this interface
// automatically via Go's structural typing, and tests can substitute a
// fake without pulling in the rest of the SDK.
type cognitoConfirmSignUpAPI interface {
	ConfirmSignUp(ctx context.Context, params *cognitoidentityprovider.ConfirmSignUpInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ConfirmSignUpOutput, error)
}

// Options bundles the runtime dependencies the handler needs. Constructed
// once at Lambda cold-start (from main → LoadOptions) and reused across
// every invocation via the closure NewHandler returns. The hot path never
// re-reads env vars or rebuilds the AWS config.
//
// CLIENT_ID is a non-secret identifier; reading it from a Lambda env var
// is fine. ClientSecret, when populated, is the confidential
// app-client secret fetched from Secrets Manager at cold-start via
// CLIENT_SECRET_ARN. While that env var is unset (the rollout window
// before generate_secret flips on the user pool client), ClientSecret
// stays empty and ConfirmSignUp does not send SECRET_HASH.
type Options struct {
	Cognito      cognitoConfirmSignUpAPI
	ClientID     string
	ClientSecret string
}

// LoadOptions runs once at Lambda init. CLIENT_ID is read through
// requiredEnv so we get a clear per-variable error if it's missing.
// CLIENT_SECRET_ARN is intentionally optional during the SECRET_HASH
// rollout: when set, the secret is fetched from Secrets Manager and
// ConfirmSignUp sends SECRET_HASH; when unset, the Lambda runs in
// public-client mode. A follow-up PR will make CLIENT_SECRET_ARN
// required once the Cognito app client is confidential.
func LoadOptions(ctx context.Context) (Options, error) {
	clientID, err := requiredEnv("CLIENT_ID")
	if err != nil {
		return Options{}, err
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		return Options{}, fmt.Errorf("load aws config: %w", err)
	}

	opts := Options{
		Cognito:  cognitoidentityprovider.NewFromConfig(cfg),
		ClientID: clientID,
	}

	if secretARN := strings.TrimSpace(os.Getenv("CLIENT_SECRET_ARN")); secretARN != "" {
		secret, err := cognitosecret.Fetch(ctx, secretsmanager.NewFromConfig(cfg), secretARN)
		if err != nil {
			return Options{}, err
		}
		opts.ClientSecret = secret
	}

	return opts, nil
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
