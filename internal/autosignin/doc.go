// Package autosignin implements the auto-sign-in Lambda's HTTP handler.
// It maps a single API Gateway route — POST /v1/auth/auto-sign-in — to
// AWS Cognito's InitiateAuth API using the USER_AUTH flow with a
// post-confirm Session.
//
// # Why it exists
//
// Cognito's ConfirmSignUp does not mint tokens — it only flips the user
// from UNCONFIRMED to CONFIRMED. Without this Lambda, a freshly-verified
// user would have to re-enter their password on /login to obtain
// AccessToken/IdToken/RefreshToken. AWS exposes a post-sign-up chain
// instead: SignUp returns a Session, that Session passes through
// ConfirmSignUp (which returns its own Session), and finally
// InitiateAuth(AuthFlow=USER_AUTH, Session=…) accepts the just-verified
// OTP as the primary auth factor and returns tokens — no password
// round-trip.
//
// # Architecture: one Lambda per route
//
// This package is one of several being carved out of the auth-api
// monolith in internal/auth. Each route is its own Lambda so we can
// scope IAM permissions per operation (this Lambda's role grants only
// cognito-idp:AdminInitiateAuth) and so cold-start cost scales with
// the just-invoked route rather than the union of every auth call.
//
// Layout mirrors aws-sdk-go-v2's per-service convention:
//
//   - autosignin.AutoSignIn is the operation.
//   - Options + LoadOptions construct cold-start state.
//   - Handler + NewHandler wrap the operation in the Lambda runtime.
//   - autosignin/types is the wire-shape sub-package (AutoSignInInput,
//     AutoSignInOutput, ErrorCode constants).
//
// Validation runs before AutoSignIn is called; errors from
// AdminInitiateAuth are translated to wire form by mapCognitoError in
// handler.go.
package autosignin
