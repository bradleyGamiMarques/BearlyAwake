// Package types holds the wire shapes for the refresh Lambda. Kept in
// a sub-package (mirroring AWS SDK convention) so consumers can import
// the data contract without pulling in the handler's runtime
// dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// RefreshInput is the JSON body POSTed to /v1/auth/refresh. Fields are
// pointers so the handler can distinguish an absent field (nil →
// MISSING_*) from a present-but-empty field (&"" → MISSING_*).
//
// Username is required because Cognito's REFRESH_TOKEN_AUTH flow on a
// confidential client computes SECRET_HASH against the same username
// it originally issued the tokens to. The web's Server Action reads
// this from the id-token cookie's cognito:username claim.
type RefreshInput struct {
	RefreshToken *string `json:"refresh_token"`
	Username     *string `json:"username"`
}

// RefreshOutput is the 200 response body. AuthenticationResult passes
// through the SDK shape verbatim so we're not re-modelling Cognito's
// tokens.
type RefreshOutput struct {
	AuthenticationResult *cognitoidptypes.AuthenticationResultType `json:"authentication_result"`
}
