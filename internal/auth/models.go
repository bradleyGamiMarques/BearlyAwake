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

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignInResponse struct {
	AuthenticationResult *types.AuthenticationResultType `json:"authentication_result,omitempty"`

	Session             *string           `json:"session,omitempty"`
	ChallengeParameters map[string]string `json:"challenge_parameters,omitempty"`

	// Populated when MFA or another challenge is required instead of tokens.
	// The UI doesn't yet handle challenges; Server Actions surface a
	// "not supported" error in that branch until MFA UI ships.
	ChallengeName types.ChallengeNameType `json:"challenge_name,omitempty"`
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
	// Username is required when the app client is confidential
	// (CLIENT_SECRET_ARN set) because Cognito's REFRESH_TOKEN_AUTH
	// flow only computes SECRET_HASH against the same username Cognito
	// originally issued the tokens to. The web's Server Action will
	// read this from the id-token cookie's cognito:username claim.
	// Optional during the SECRET_HASH rollout window when no secret is
	// loaded.
	Username string `json:"username,omitempty"`
}

type RefreshResponse struct {
	AuthenticationResult *types.AuthenticationResultType `json:"authentication_result"`
}

type SignOutRequest struct {
	RefreshToken string `json:"refresh_token"`
}
