// Package types holds the wire shapes for the sign-up Lambda. Kept in a
// sub-package (mirroring AWS SDK convention) so consumers can import the
// data contract without pulling in the handler's runtime dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// SignUpInput is the JSON body POSTed to /v1/auth/sign-up. Email and
// Password are pointers so the handler can distinguish absent fields
// (nil → MISSING_*) from present-but-empty fields (&"" → INVALID_*).
type SignUpInput struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

// SignUpOutput is the 200 response body. CodeDeliveryDetails passes through
// the SDK shape verbatim so we're not re-modelling Cognito's response.
//
// Session is the post-sign-up auth-chain handle Cognito returns. The
// frontend forwards it to /auth/confirm-sign-up; Cognito then treats the
// just-delivered verification code as the primary auth factor and the
// follow-up InitiateAuth(USER_AUTH, Session) can mint tokens without a
// separate password round-trip.
type SignUpOutput struct {
	UserSub             *string                                  `json:"user_sub"`
	CodeDeliveryDetails *cognitoidptypes.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
	Session             *string                                  `json:"session,omitempty"`
	UserConfirmed       bool                                     `json:"user_confirmed"`
}
