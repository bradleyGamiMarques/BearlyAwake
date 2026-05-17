// Package signout implements the sign-out Lambda's HTTP handler. It
// maps a single API Gateway route — POST /v1/auth/sign-out — to AWS
// Cognito's RevokeToken API.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is becoming its own Lambda so we
// can scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:RevokeToken), and so cold-start cost scales with the
// just-invoked route rather than the union of every auth call.
//
// # Why this Lambda is shaped differently from its siblings
//
// RevokeToken on a confidential app client carries ClientSecret as a
// direct field on the input, not SECRET_HASH inside an AuthParameters
// map. The Options struct still fetches ClientSecret from Secrets
// Manager at cold-start the same way every other per-route Lambda
// does — it just passes the value through verbatim.
//
// # Why RevokeToken instead of GlobalSignOut
//
// RevokeToken kills the refresh token only. Access and id tokens stay
// valid until their natural 60-minute expiry, but the web's Server
// Action clears the cookies that hold them, so the browser can't use
// them, and no new token pair can be minted without the revoked
// refresh token. GlobalSignOut would also kill every other session
// the account has across other devices, which is heavier than the
// UI's "log out from this browser" intent.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - signout.SignOut is the operation (analogous to *Client.RevokeToken).
//   - Options + LoadOptions construct cold-start state (analogous to the
//     SDK's Options struct).
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - signout/types is the wire-shape sub-package (SignOutInput,
//     SignOutOutput, ErrorCode).
//
// Validation runs before SignOut is called; errors from SignOut are
// translated to wire form by mapCognitoError in handler.go.
package signout
