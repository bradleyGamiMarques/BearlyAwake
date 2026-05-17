// Package types holds the wire shapes for the sign-in Lambda. Kept in a
// sub-package (mirroring AWS SDK convention) so consumers can import the
// data contract without pulling in the handler's runtime dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// SignInInput is the JSON body POSTed to /v1/auth/sign-in. Email and
// Password are pointers so the handler can distinguish an absent field
// (nil → MISSING_*) from a present-but-empty field (&"" → INVALID_* /
// MISSING_*).
type SignInInput struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

// SignInOutput is the 200 response body. AuthenticationResult passes
// through the SDK shape verbatim so we're not re-modelling Cognito's
// tokens. ChallengeName / Session / ChallengeParameters are populated
// when Cognito returns a challenge (e.g. MFA) instead of tokens; the UI
// surfaces those today as "not supported" until MFA support ships.
type SignInOutput struct {
	AuthenticationResult *cognitoidptypes.AuthenticationResultType `json:"authentication_result,omitempty"`
	Session              *string                                   `json:"session,omitempty"`
	ChallengeParameters  map[string]string                         `json:"challenge_parameters,omitempty"`
	ChallengeName        cognitoidptypes.ChallengeNameType         `json:"challenge_name,omitempty"`
}
