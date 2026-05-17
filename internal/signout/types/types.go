// Package types holds the wire shapes for the sign-out Lambda. Kept in
// a sub-package (mirroring AWS SDK convention) so consumers can import
// the data contract without pulling in the handler's runtime
// dependencies.
package types

// SignOutInput is the JSON body POSTed to /v1/auth/sign-out.
// RefreshToken is a pointer so the handler can distinguish an absent
// field (nil → MISSING_REFRESH_TOKEN) from a present-but-empty field
// (&"" → MISSING_REFRESH_TOKEN).
type SignOutInput struct {
	RefreshToken *string `json:"refresh_token"`
}

// SignOutOutput is the 200 response body. The route returns no payload
// on success — the client just clears its cookies — but defining the
// type explicitly keeps the wire shape discoverable and gives tests
// something to decode against.
type SignOutOutput struct{}
