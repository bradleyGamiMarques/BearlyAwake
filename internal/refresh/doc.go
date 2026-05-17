// Package refresh implements the refresh Lambda's HTTP handler. It maps
// a single API Gateway route — POST /v1/auth/refresh — to AWS Cognito's
// InitiateAuth API with the REFRESH_TOKEN_AUTH flow.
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
// # Why the request body carries the username
//
// REFRESH_TOKEN_AUTH on a confidential client requires SECRET_HASH
// computed against the same username Cognito originally issued the
// tokens to. The client passes that username in the body (read from
// the id-token cookie's cognito:username claim by the web's Server
// Action) so we don't need to crack open the refresh token here just
// to derive a key Cognito will recompute.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - refresh.Refresh is the operation (analogous to *Client.InitiateAuth).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - refresh/types is the wire-shape sub-package (RefreshInput,
//     RefreshOutput, ErrorCode).
//
// Validation runs before Refresh is called; errors from Refresh are
// translated to wire form by mapCognitoError in handler.go.
package refresh
