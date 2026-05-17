// Package types holds the wire shapes for the resend-confirmation
// Lambda. Kept in a sub-package (mirroring AWS SDK convention) so
// consumers can import the data contract without pulling in the
// handler's runtime dependencies.
package types

import cognitoidptypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// ResendConfirmationCodeInput is the JSON body POSTed to
// /v1/auth/resend-confirmation. Email is a pointer so the handler can
// distinguish an absent field (nil → MISSING_EMAIL) from a
// present-but-empty field (&"" → INVALID_EMAIL).
type ResendConfirmationCodeInput struct {
	Email *string `json:"email"`
}

// ResendConfirmationCodeOutput is the 200 response body.
// CodeDeliveryDetails passes through the SDK shape verbatim so we're
// not re-modelling Cognito's response.
type ResendConfirmationCodeOutput struct {
	CodeDeliveryDetails *cognitoidptypes.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
}
