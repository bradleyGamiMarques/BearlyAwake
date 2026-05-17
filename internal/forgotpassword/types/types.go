// Package types holds the wire shapes for the forgot-password Lambda.
// Kept in a sub-package (mirroring AWS SDK convention) so consumers can
// import the data contract without pulling in the handler's runtime
// dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// ForgotPasswordInput is the JSON body POSTed to
// /v1/auth/forgot-password. Email is a pointer so the handler can
// distinguish an absent field (nil → MISSING_EMAIL) from a
// present-but-empty field (&"" → INVALID_EMAIL).
type ForgotPasswordInput struct {
	Email *string `json:"email"`
}

// ForgotPasswordOutput is the 200 response body. CodeDeliveryDetails
// passes through the SDK shape verbatim so we're not re-modelling
// Cognito's response.
type ForgotPasswordOutput struct {
	CodeDeliveryDetails *cognitoidptypes.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
}
