// Package types holds the wire shapes for the confirm-sign-up Lambda.
// Kept in a sub-package (mirroring AWS SDK convention) so consumers can
// import the data contract without pulling in the handler's runtime
// dependencies.
package types

// ConfirmSignUpInput is the JSON body POSTed to /v1/auth/confirm-sign-up.
// Email and Code are pointers so the handler can distinguish absent fields
// (nil → MISSING_*) from present-but-empty fields (&"" → INVALID_*).
type ConfirmSignUpInput struct {
	Email *string `json:"email"`
	Code  *string `json:"code"`
}

// ConfirmSignUpOutput is the 200 response body. ConfirmSignUp has no
// meaningful payload — Cognito flips the user from UNCONFIRMED to
// CONFIRMED and that's it. The empty struct marshals to {}, which is
// what the web client already expects.
type ConfirmSignUpOutput struct{}
