package autosignin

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

// cognitoAutoSignInAPI is the narrow Cognito surface this Lambda actually
// calls. Naming the interface after the operation (rather than a generic
// cognitoAPI) keeps sibling per-route packages — internal/signup,
// internal/confirmsignup, etc. — distinguishable when reading across
// them. *cognitoidentityprovider.Client satisfies this interface
// automatically via Go's structural typing, and tests can substitute a
// fake without pulling in the rest of the SDK.
type cognitoAutoSignInAPI interface {
	AdminInitiateAuth(ctx context.Context, params *cognitoidentityprovider.AdminInitiateAuthInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminInitiateAuthOutput, error)
}

// Options bundles the runtime dependencies the handler needs. Constructed
// once at Lambda cold-start (from main → LoadOptions) and reused across
// every invocation via the closure NewHandler returns. The hot path
// never re-reads env vars or rebuilds the AWS config.
//
// USER_POOL_ID and CLIENT_ID are non-secret identifiers; reading them
// from Lambda env vars is fine. ClientSecret is the confidential
// app-client secret fetched from Secrets Manager at cold-start via
// CLIENT_SECRET_ARN — the app client is permanently confidential, so
// the field is always populated and AdminInitiateAuth always sends
// SECRET_HASH inside AuthParameters.
type Options struct {
	Cognito      cognitoAutoSignInAPI
	UserPoolID   string
	ClientID     string
	ClientSecret string
}

// LoadOptions runs once at Lambda init. Each required env var is read
// through requiredEnv so we get a clear per-variable error if one is
// missing. CLIENT_SECRET_ARN is required: the app client is
// confidential, and a Lambda that started without it would fail every
// AdminInitiateAuth call with "Unable to verify secret hash for client
// …". Fail loudly at cold-start instead.
func LoadOptions(ctx context.Context) (Options, error) {
	poolID, err := requiredEnv("USER_POOL_ID")
	if err != nil {
		return Options{}, err
	}
	clientID, err := requiredEnv("CLIENT_ID")
	if err != nil {
		return Options{}, err
	}
	secretARN, err := requiredEnv("CLIENT_SECRET_ARN")
	if err != nil {
		return Options{}, err
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		return Options{}, fmt.Errorf("load aws config: %w", err)
	}

	secret, err := cognitosecret.Fetch(ctx, secretsmanager.NewFromConfig(cfg), secretARN)
	if err != nil {
		return Options{}, err
	}

	return Options{
		Cognito:      cognitoidentityprovider.NewFromConfig(cfg),
		UserPoolID:   poolID,
		ClientID:     clientID,
		ClientSecret: secret,
	}, nil
}

// addSecretHash inserts SECRET_HASH into an AdminInitiateAuth
// AuthParameters map. SECRET_HASH lives alongside USERNAME (rather than
// as a top-level field) because AdminInitiateAuth funnels every flow's
// parameters through the same string→string map.
func (o Options) addSecretHash(authParams map[string]string, username string) {
	authParams["SECRET_HASH"] = cognitosecret.Hash(username, o.ClientID, o.ClientSecret)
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
