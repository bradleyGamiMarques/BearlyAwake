// Package types holds the wire shapes for the auto-sign-in Lambda. Kept
// in a sub-package (mirroring AWS SDK convention) so consumers can import
// the data contract without pulling in the handler's runtime
// dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// AutoSignInInput is the JSON body POSTed to /v1/auth/auto-sign-in.
// Email and Session are pointers so the handler can distinguish absent
// fields (nil → MISSING_*) from present-but-empty fields (&"" →
// INVALID_*).
//
// Session is the auth-chain handle returned by /auth/confirm-sign-up.
// Cognito's USER_AUTH flow treats it as proof the user just completed
// email/SMS OTP confirmation and mints tokens without a password.
type AutoSignInInput struct {
	Email   *string `json:"email"`
	Session *string `json:"session"`
}

// AutoSignInOutput is the 200 response body. AuthenticationResult passes
// through the SDK shape verbatim so we're not re-modelling Cognito's
// response.
//
// AuthenticationResult is populated on a clean auto-sign-in. If the user
// pool requires an additional challenge (e.g. MFA), Cognito returns
// ChallengeName + Session + ChallengeParameters instead; the frontend
// surfaces a "MFA not supported here" error in that branch until MFA UI
// ships.
//
// Field order is GC-friendly (pointer-bearing fields first, the
// string-typed ChallengeName last) so the runtime's pointer-scan
// stops before the string's length word — see betteralign.
type AutoSignInOutput struct {
	AuthenticationResult *cognitoidptypes.AuthenticationResultType `json:"authentication_result,omitempty"`
	Session              *string                                   `json:"session,omitempty"`
	ChallengeParameters  map[string]string                         `json:"challenge_parameters,omitempty"`
	ChallengeName        cognitoidptypes.ChallengeNameType         `json:"challenge_name,omitempty"`
}
