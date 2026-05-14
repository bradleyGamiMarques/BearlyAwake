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
type SignUpOutput struct {
	UserSub             *string                                  `json:"user_sub"`
	CodeDeliveryDetails *cognitoidptypes.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
	UserConfirmed       bool                                     `json:"user_confirmed"`
}
