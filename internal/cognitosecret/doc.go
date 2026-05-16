// Package cognitosecret holds the two operations the auth Lambdas need
// when the Cognito app client is confidential (generate_secret = true):
// deriving SECRET_HASH for credentialed API calls, and fetching the
// client secret from AWS Secrets Manager once at Lambda cold-start.
//
// The package is intentionally tiny and dependency-light so each
// per-route Lambda (auth-api, signup, confirmsignup, …) can import it
// without dragging additional surface area in.
package cognitosecret
