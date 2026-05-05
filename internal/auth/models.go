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
	UserConfirmed       bool                           `json:"user_confirmed"`
	CodeDeliveryDetails *types.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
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

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInResponse struct {
	AuthenticationResult *types.AuthenticationResultType `json:"authentication_result,omitempty"`

	// Populated when MFA or another challenge is required instead of tokens.
	// The UI doesn't yet handle challenges; Server Actions surface a
	// "not supported" error in that branch until MFA UI ships.
	ChallengeName       types.ChallengeNameType `json:"challenge_name,omitempty"`
	Session             *string                 `json:"session,omitempty"`
	ChallengeParameters map[string]string       `json:"challenge_parameters,omitempty"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ForgotPasswordResponse struct {
	CodeDeliveryDetails *types.CodeDeliveryDetailsType `json:"code_delivery_details,omitempty"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResponse struct {
	AuthenticationResult *types.AuthenticationResultType `json:"authentication_result"`
}

type SignOutRequest struct {
	RefreshToken string `json:"refresh_token"`
}
