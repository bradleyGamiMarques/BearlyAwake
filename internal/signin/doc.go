// Package signin implements the sign-in Lambda's HTTP handler. It maps
// a single API Gateway route — POST /v1/auth/sign-in — to AWS Cognito's
// InitiateAuth API with the USER_PASSWORD_AUTH flow.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:InitiateAuth), and so cold-start cost scales with the
// just-invoked route rather than the union of every auth call.
//
// Why InitiateAuth (non-admin) instead of AdminInitiateAuth: the Cognito
// app client is permanently confidential, so SECRET_HASH already
// satisfies client authentication. The non-admin variant derives the
// user pool from ClientId, dropping the USER_POOL_ID env var and
// tightening the IAM grant from AdminInitiateAuth → InitiateAuth.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - signin.SignIn is the operation (analogous to *Client.InitiateAuth).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - signin/types is the wire-shape sub-package (SignInInput,
//     SignInOutput, ErrorCode).
//
// Validation runs before SignIn is called; errors from SignIn are
// translated to wire form by mapCognitoError in handler.go.
package signin
