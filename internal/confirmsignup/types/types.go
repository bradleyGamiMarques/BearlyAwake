// Package types holds the wire shapes for the confirm-sign-up Lambda.
// Kept in a sub-package (mirroring AWS SDK convention) so consumers can
// import the data contract without pulling in the handler's runtime
// dependencies.
package types

// ConfirmSignUpInput is the JSON body POSTed to /v1/auth/confirm-sign-up.
// Email and Code are pointers so the handler can distinguish absent fields
// (nil → MISSING_*) from present-but-empty fields (&"" → INVALID_*).
//
// Session is the auth-chain handle returned by SignUp. When the frontend
// forwards it here, Cognito treats this confirm call as the second leg
// of the post-sign-up auto-sign-in flow and returns its own Session in
// the response, suitable for handing to InitiateAuth(USER_AUTH).
type ConfirmSignUpInput struct {
	Email   *string `json:"email"`
	Code    *string `json:"code"`
	Session *string `json:"session,omitempty"`
}

// ConfirmSignUpOutput is the 200 response body. Cognito flips the user
// from UNCONFIRMED to CONFIRMED; if the incoming request carried a
// Session from SignUp, Cognito also returns a Session here that the
// frontend can pass to InitiateAuth(USER_AUTH) to mint tokens without
// a separate password round-trip.
type ConfirmSignUpOutput struct {
	Session *string `json:"session,omitempty"`
}
