// Package types holds the wire shapes for the reset-password Lambda.
// Kept in a sub-package (mirroring AWS SDK convention) so consumers can
// import the data contract without pulling in the handler's runtime
// dependencies.
package types

// ResetPasswordInput is the JSON body POSTed to
// /v1/auth/reset-password. Fields are pointers so the handler can
// distinguish an absent field (nil → MISSING_*) from a present-but-empty
// field (&"" → INVALID_* / MISSING_*).
type ResetPasswordInput struct {
	Email       *string `json:"email"`
	Code        *string `json:"code"`
	NewPassword *string `json:"new_password"`
}

// ResetPasswordOutput is the 200 response body. The route returns no
// payload on success — the client decides whether to route the user to
// /sign-in or to auto-sign-in via a separate request — but defining the
// type explicitly keeps the wire shape discoverable and gives tests
// something to decode against.
type ResetPasswordOutput struct{}
