package cognitosecret

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// Hash derives the SECRET_HASH that a confidential Cognito app client
// must send with every credentialed API call. Cognito specifies it as
// base64(HMAC-SHA256(key=clientSecret, message=username + clientId)).
// Callers should pass the username Cognito will use to identify the
// user — for email-as-username pools, that is the email address exactly
// as it was sent in the request body.
func Hash(username, clientID, clientSecret string) string {
	mac := hmac.New(sha256.New, []byte(clientSecret))
	mac.Write([]byte(username + clientID))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// SecretsManagerAPI is the narrow Secrets Manager surface Fetch uses.
// Defining it here (rather than using the concrete
// *secretsmanager.Client) lets tests substitute a fake without pulling
// in the rest of the SDK. *secretsmanager.Client satisfies this
// interface automatically via Go's structural typing.
type SecretsManagerAPI interface {
	GetSecretValue(ctx context.Context, params *secretsmanager.GetSecretValueInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

// Fetch reads a secret string from AWS Secrets Manager by ARN and
// returns its trimmed contents. Cognito client secrets are opaque
// strings whose trailing whitespace is never meaningful and would
// silently break the HMAC, so we trim defensively. The ARN is folded
// into the error so cold-start failures are diagnosable from a single
// CloudWatch log line.
func Fetch(ctx context.Context, api SecretsManagerAPI, arn string) (string, error) {
	out, err := api.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(arn),
	})
	if err != nil {
		return "", fmt.Errorf("get secret %q: %w", arn, err)
	}
	if out.SecretString == nil {
		return "", fmt.Errorf("get secret %q: SecretString is nil", arn)
	}
	value := strings.TrimSpace(*out.SecretString)
	if value == "" {
		return "", fmt.Errorf("get secret %q: SecretString is empty", arn)
	}
	return value, nil
}
