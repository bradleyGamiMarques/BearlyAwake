package auth

import "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

// Requests stay slim — we deliberately don't expose every SDK input field
// (analytics metadata, validation data, client metadata, etc.) on the
// public API. Responses pass SDK types through directly so we're not
// re-implementing types like CodeDeliveryDetails or AuthenticationResult.

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignUpResponse struct {
	UserSub             *string                        `json:"user_sub"`
	CodeDeliveryDetails *types.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
	UserConfirmed       bool                           `json:"user_confirmed"`
}

type ConfirmSignUpRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type ResendConfirmationRequest struct {
	Email string `json:"email"`
}

type ResendConfirmationResponse struct {
	CodeDeliveryDetails *types.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
}

type SignOutRequest struct {
	RefreshToken string `json:"refresh_token"`
}
